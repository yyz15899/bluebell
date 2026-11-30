package redis

import (
	"context"
	"fmt"
)

const KeyRoomPubSub = "room:%s:pubsub"

// 广播数据
func PublishMsg(ctx context.Context, rid string, data []byte) error {
	channel := fmt.Sprintf(KeyRoomPubSub, rid)
	err := RDB.Publish(ctx, channel, data).Err()
	if err != nil {
		return err
	}
	return nil
}

// 读取不同实例的msg 只要rid相同
func SubscribeMsg(ctx context.Context, rid string, onMsg func([]byte)) error {
	channel := fmt.Sprintf(KeyRoomPubSub, rid)
	sub := RDB.Subscribe(ctx, channel) // 发布信息在不同实例
	defer sub.Close()

	messages := sub.Channel()
	for {
		select {
		case <-ctx.Done():
			return nil
		case msg, ok := <-messages: // 等待这个频道(接收所有满足rid的实例的信息)的下一条消息
			if !ok {
				return fmt.Errorf("房间 %s 的 Redis 订阅通道已关闭", rid)
			}
			onMsg([]byte(msg.Payload))
		}

	}

	// fmt.Println(msg.Channel)
	// fmt.Println(msg.Payload)

}
