package models

import (
	"context"
	"encoding/json"
	"log"
	"time"
	"web_app/03-dao/redis"

	"github.com/coder/websocket"
)

type WsPacket struct {
	RoomID string
	Data   []byte
}

// 按房间管理链接
type room struct {
	clients map[*Client]struct{}
	cancel  context.CancelFunc
}

// 管理一组连接
type Hub struct {
	clients    map[*Client]bool
	broadcast  chan *WsPacket // 传入需要广播的id,信息
	register   chan *Client
	unregister chan *Client
	// RidExist   map[string]bool
	rooms       map[string]*room
	roomCancels map[string]context.CancelFunc
}

type Client struct {
	Hub      *Hub //凡是有状态的对象，字段和参数一律传指针
	Conn     *websocket.Conn
	UID      int64
	Send     chan []byte
	Username string
	RoomID   string // 房间ID
}

func NewHub() *Hub {
	return &Hub{
		clients:     make(map[*Client]bool),
		broadcast:   make(chan *WsPacket),
		register:    make(chan *Client),
		unregister:  make(chan *Client),
		roomCancels: make(map[string]context.CancelFunc, 0),
		rooms:       make(map[string]*room),
	}
}

var GlobalHub = NewHub() // 拿到返回的函数值
var packet *WsPacket

// 这里使用全局变量封装的好处：
// 全局唯一性(建立client之间的联系)		也利于跨包调用(也基于唯一性)		包级别的初始化(保证在处理任何请求前map和chan已经make完毕(快于main函数初始化),防止nil导致的Panic或死锁,且天生线程安全)

func (h *Hub) removeClient(c *Client) {
	r := h.rooms[c.RoomID]
	if r == nil {
		return
	}
	// 房间还存在
	if _, exist := r.clients[c]; !exist { //Client不存在clients中 即当前用户不存在
		return
	}

	delete(r.clients, c)
	close(c.Send)

	if len(r.clients) == 0 {
		r.cancel()
		delete(h.rooms, c.RoomID)
	}
}

func (h *Hub) Run() { // map 只有 Run 一个 goroutine 能碰
	for {
		select {
		case c := <-h.register:
			roomID := c.RoomID
			r, exists := h.rooms[roomID]

			if !exists {
				ctx, cancel := context.WithCancel(context.Background())
				r = &room{
					clients: make(map[*Client]struct{}),
					cancel:  cancel,
				}
				h.rooms[roomID] = r

				go func() {
					err := redis.SubscribeMsg(ctx, roomID, func(data []byte) {
						h.Broadcast(roomID, data)
					})
					if err != nil && ctx.Err() == nil {
						log.Printf("房间 %s 的 Redis 订阅退出: %v", roomID, err)
					}
				}()
			}

			r.clients[c] = struct{}{}
		case c := <-h.unregister: // 退出的客户(c)
			h.removeClient(c) // 全部退出后先关闭room(删除roomid)
		case packet = <-h.broadcast: // 按照rid广播信息
			r := h.rooms[packet.RoomID]
			if r == nil {
				continue // 房间没有人 Room没了
			}
			for client := range r.clients {
				select {
				case client.Send <- packet.Data: // 广播id的信道有空位
				default: // 信道满了,直接踢下线
					h.removeClient(client) // 也要删除roomid
				}
			}
		}
	}

}
func (h *Hub) Register(c *Client) {
	h.register <- c
}

func (h *Hub) UnRegister(c *Client) {
	// if !h.clients[c] {
	// 	return
	// }
	h.unregister <- c
}

// 广播
func (h *Hub) Broadcast(roomid string, msg []byte) {
	h.broadcast <- &WsPacket{RoomID: roomid, Data: msg}
}

// 写泵
func (c *Client) WritePump() { // 绑定Client结构体
	ctx := context.Background() //gin的context在HTTP Handle后就会被回收,但WritePump要活到连接断开,因此要自己造ctx
	pingticker := time.NewTicker(30 * time.Second)
	defer func() {
		pingticker.Stop()                                   //停止计时,释放资源
		_ = c.Conn.Close(websocket.StatusNormalClosure, "") // 兜底关闭底层连接
	}()

	for {
		select {
		case msg, ok := <-c.Send: // 信道收到了信息
			if !ok {
				return
			}
			pctx, cancel := context.WithTimeout(ctx, 15*time.Second)
			err := c.Conn.Write(pctx, websocket.MessageText, msg)
			cancel()
			if err != nil {
				return
			}
		case <-pingticker.C:
			pctx, cancel := context.WithTimeout(ctx, 15*time.Second) // 一次等15S  若15s内客户端还没返回pong  则取消本次操作                                                 //
			err := c.Conn.Ping(pctx)
			cancel() // 15s 已到 释放资源
			if err != nil {
				return
			}
		}
	}
}

func (c *Client) PublishToRoom(ctx context.Context, rid string, data []byte) error {
	err := redis.PublishMsg(ctx, rid, data)
	if err != nil {
		return err
	}
	return nil
}

// 读泵
func (c *Client) ReadPump() {
	ctx := context.Background()

	defer func() {
		c.Hub.UnRegister(c)                                 // 踢掉客户(已经关闭连接的客户)
		_ = c.Conn.Close(websocket.StatusNormalClosure, "") // 兜底关闭底层连接
	}()

	for {
		_, msg, err := c.Conn.Read(ctx)
		if err != nil {
			return // 退出函数前还会执行defer
		}
		// 将byte[]与id,name,time存到结构体中
		var rep Message
		if err := json.Unmarshal(msg, &rep); err != nil {
			continue
		} // 这里用户收到的其余三个参数为0,"","",且用户可以直接在msg中伪造name,id,sendtime,例如 wsA.send('{"uid":1,"username":"admin","msg":"我是管理员"}')
		// 但下面三行可以直接赋值覆盖掉	(以后再改进)
		rep.UID = c.UID
		rep.Username = c.Username
		rep.SendTime = time.Now().Unix()

		// 将结构体转为byte[],为了后续广播
		msg, err = json.Marshal(&rep)
		if err != nil {
			continue
		}
		// redis广播
		err = c.PublishToRoom(ctx, c.RoomID, msg)
		if err != nil {
			return
		}
	}
}
