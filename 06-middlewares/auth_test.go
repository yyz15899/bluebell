package middlewares

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	redisdao "web_app/03-dao/redis"
	pkg "web_app/07-pkg"
	"web_app/07-pkg/jwt"

	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	goredis "github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// setupAuthTest starts an in-memory Redis and wires it into the redis DAO.
func setupAuthTest(t *testing.T) *miniredis.Miniredis {
	t.Helper()
	t.Setenv("BLUEBELL_JWT_SECRET", "unit-test-secret-0123456789abcdef0123456789")
	gin.SetMode(gin.TestMode)
	zap.ReplaceGlobals(zap.NewNop())
	mr := miniredis.RunT(t)
	client := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
	old := redisdao.RDB
	redisdao.RDB = client
	t.Cleanup(func() {
		client.Close()
		redisdao.RDB = old
	})
	return mr
}

func callAuth(authHeader string) (*httptest.ResponseRecorder, bool) {
	r := gin.New()
	nextCalled := false
	r.GET("/x", JWTAuthMiddleware(), func(c *gin.Context) {
		nextCalled = true
		c.Status(http.StatusOK)
	})
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w, nextCalled
}

func respCode(t *testing.T, w *httptest.ResponseRecorder) pkg.ResCode {
	t.Helper()
	var body struct {
		Code pkg.ResCode `json:"code"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response %q: %v", w.Body.String(), err)
	}
	return body.Code
}

func TestJWTAuthMiddleware(t *testing.T) {
	const uid = int64(42)

	t.Run("valid token passes", func(t *testing.T) {
		mr := setupAuthTest(t)
		tok, err := jwt.GenToken(uid, "u")
		if err != nil {
			t.Fatal(err)
		}
		mr.Set(fmt.Sprintf("bluebell:login:%d", uid), tok)
		w, next := callAuth("Bearer " + tok)
		if !next {
			t.Fatalf("expected next handler to run, body=%s", w.Body.String())
		}
	})

	t.Run("missing login state is invalid token", func(t *testing.T) {
		setupAuthTest(t)
		tok, _ := jwt.GenToken(uid, "u")
		w, next := callAuth("Bearer " + tok)
		if next {
			t.Fatal("next handler must not run")
		}
		if got := respCode(t, w); got != pkg.CodeInvalidToken {
			t.Fatalf("code = %d, want %d", got, pkg.CodeInvalidToken)
		}
	})

	t.Run("token replaced elsewhere is invalid token", func(t *testing.T) {
		mr := setupAuthTest(t)
		tok, _ := jwt.GenToken(uid, "u")
		mr.Set(fmt.Sprintf("bluebell:login:%d", uid), "some-other-token")
		w, next := callAuth("Bearer " + tok)
		if next {
			t.Fatal("next handler must not run")
		}
		if got := respCode(t, w); got != pkg.CodeInvalidToken {
			t.Fatalf("code = %d, want %d", got, pkg.CodeInvalidToken)
		}
	})

	t.Run("redis failure is server busy", func(t *testing.T) {
		mr := setupAuthTest(t)
		tok, _ := jwt.GenToken(uid, "u")
		mr.Set(fmt.Sprintf("bluebell:login:%d", uid), tok)
		mr.Close() // simulate Redis being down
		w, next := callAuth("Bearer " + tok)
		if next {
			t.Fatal("next handler must not run")
		}
		if got := respCode(t, w); got != pkg.CodeServerBusy {
			t.Fatalf("code = %d, want %d (CodeServerBusy)", got, pkg.CodeServerBusy)
		}
	})
}
