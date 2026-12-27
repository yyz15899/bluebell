package logic

import (
	"errors"
	"strconv"
	"testing"
	"time"

	"web_app/03-dao/redis"
	models "web_app/05-models"
	pkg "web_app/07-pkg"

	"github.com/alicebob/miniredis/v2"
	goredis "github.com/redis/go-redis/v9"
)

const votePostID int64 = 9007199254740993

func setupVote(t *testing.T, created time.Time) {
	t.Helper()
	// 每个测试独占临时 Redis。DAO 使用全局客户端，所以测试之间不能并行替换它。
	server := miniredis.RunT(t)
	old := redis.RDB
	// 让并发请求在同一连接上排队，旧实现的多次读就能交错在写回之前。
	redis.RDB = goredis.NewClient(&goredis.Options{Addr: server.Addr(), PoolSize: 1, MaxActiveConns: 1})
	t.Cleanup(func() {
		redis.RDB.Close()
		redis.RDB = old
	})
	if err := redis.CreatePostRecord(votePostID, created); err != nil {
		t.Fatal(err)
	}
}

func checkVoteCode(t *testing.T, err error, want pkg.ResCode) {
	t.Helper()
	var biz *pkg.BizError
	if !errors.As(err, &biz) || biz.Code != want {
		t.Errorf("got %v, want business code %d", err, want)
	}
}

func checkScore(t *testing.T, key string, id int64, want float64) {
	t.Helper()
	got, err := redis.RDB.ZScore(t.Context(), key, strconv.FormatInt(id, 10)).Result()
	if err != nil || got != want {
		t.Errorf("ZSCORE %s %d = %v, %v; want %v", key, id, got, err, want)
	}
}

func concurrentLikes(t *testing.T, users []int64, wantSuccess int) {
	t.Helper()
	start := make(chan struct{})
	results := make(chan error, len(users))
	for _, uid := range users {
		go func() {
			<-start
			results <- PostLike(&models.PostLikeData{PostID: votePostID, Direction: 1}, uid)
		}()
	}
	close(start)
	success := 0
	for range users {
		if err := <-results; err == nil {
			success++
		} else {
			checkVoteCode(t, err, pkg.CodeLikeRepeat)
		}
	}
	if success != wantSuccess {
		t.Errorf("successful votes = %d, want %d", success, wantSuccess)
	}
}

func TestPostLikeConcurrentSameUser(t *testing.T) {
	setupVote(t, time.Now())
	const uid = 42
	users := make([]int64, 20)
	for i := range users {
		users[i] = uid
	}
	checkScore(t, redis.GetKeyForVoteNum(), votePostID, 0)
	concurrentLikes(t, users, 1)
	checkScore(t, redis.GetKeyForVoteNum(), votePostID, 1)
	checkScore(t, redis.GetKeyForPostVote(votePostID), uid, 1)

	dislike := &models.PostLikeData{PostID: votePostID, Direction: -1}
	if err := PostLike(dislike, uid); err != nil {
		t.Fatal(err)
	}
	checkScore(t, redis.GetKeyForVoteNum(), votePostID, -1)
	checkVoteCode(t, PostLike(dislike, uid), pkg.CodeUnLikeRepeat)
	checkScore(t, redis.GetKeyForVoteNum(), votePostID, -1)
	checkScore(t, redis.GetKeyForPostVote(votePostID), uid, -1)
}

func TestPostLikeConcurrentDistinctUsers(t *testing.T) {
	setupVote(t, time.Now())
	users := make([]int64, 20)
	for i := range users {
		users[i] = 9007199254740992 + int64(i)
	}
	concurrentLikes(t, users, 20)
	checkScore(t, redis.GetKeyForVoteNum(), votePostID, 20)
	for _, uid := range users {
		checkScore(t, redis.GetKeyForPostVote(votePostID), uid, 1)
	}
}

func TestPostLikeExpired(t *testing.T) {
	setupVote(t, time.Now().Add(-7*24*time.Hour-time.Minute))
	err := PostLike(&models.PostLikeData{PostID: votePostID, Direction: 1}, 42)
	checkVoteCode(t, err, pkg.CodeVoteTimeExpired)
	checkScore(t, redis.GetKeyForVoteNum(), votePostID, 0)
}

func TestPostLikeInvalidDirection(t *testing.T) {
	setupVote(t, time.Now())
	err := PostLike(&models.PostLikeData{PostID: votePostID, Direction: 0}, 42)
	checkVoteCode(t, err, pkg.CodeVoteDirectionInvalid)
	checkScore(t, redis.GetKeyForVoteNum(), votePostID, 0)
}

func TestPostLikeCounterError(t *testing.T) {
	setupVote(t, time.Now())
	// 模拟净票键类型异常，计数失败时不能留下已投票的方向。
	if err := redis.RDB.Set(t.Context(), redis.GetKeyForVoteNum(), "wrong type", 0).Err(); err != nil {
		t.Fatal(err)
	}
	err := PostLike(&models.PostLikeData{PostID: votePostID, Direction: 1}, 42)
	checkVoteCode(t, err, pkg.CodeServerBusy)
	err = redis.RDB.ZScore(t.Context(), redis.GetKeyForPostVote(votePostID), "42").Err()
	if !errors.Is(err, goredis.Nil) {
		t.Errorf("expected no vote after failed count, got %v", err)
	}
}
