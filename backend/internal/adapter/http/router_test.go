package http

import (
	"bytes"
	"context"
	"encoding/gob"
	"encoding/json"
	"image"
	"image/png"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	gin_adapter "github.com/39george/scs_gin_adapter"
	"github.com/aggieworks/dibs/internal/adapter/auth/jwt"
	"github.com/aggieworks/dibs/internal/adapter/auth/oauth"
	"github.com/aggieworks/dibs/internal/adapter/gemini"
	"github.com/aggieworks/dibs/internal/adapter/http/handler"
	"github.com/aggieworks/dibs/internal/adapter/http/middleware"
	"github.com/aggieworks/dibs/internal/adapter/store/localupload"
	"github.com/aggieworks/dibs/internal/adapter/store/postgres"
	"github.com/aggieworks/dibs/internal/adapter/store/postgres/repository"
	"github.com/aggieworks/dibs/internal/config"
	"github.com/aggieworks/dibs/internal/core/model"
	"github.com/aggieworks/dibs/internal/core/service"
	"github.com/aggieworks/dibs/internal/core/utils/testhelpers"
	"github.com/alexedwards/scs/v2"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// CreateTestRouter creates a new test Router instance containing all services and using a testcontainer instance of Postgres..
func CreateTestRouter(t *testing.T, ctx context.Context) (*Router, error) {
	// Create configuration with test Postgres container
	pgContainer, err := testhelpers.CreateTestPostgresContainer(ctx)
	if err != nil {
		t.Fatalf("start test Postgres: %v", err)
	}
	t.Cleanup(func() {
		if err := pgContainer.Terminate(context.Background()); err != nil {
			t.Error(err)
		}
	})

	cfg := &config.Config{
		App: &config.App{
			Env: "production",
		},
		DB: pgContainer.DBCfg,
		HTTP: &config.HTTP{
			Host: "",
			Port: "8080",
		},
		OAUTH: &config.OAUTH{
			ID:       "id",
			Secret:   "secret",
			Callback: "callback",
		},
	}
	dir := t.TempDir()
	localStorage := localupload.NewLocalStorage("http://localhost:8080", dir)
	localUploadHandler := handler.NewLocalUploadHandler(dir)

	// Create services
	jwtService := jwt.NewJWTService("secret")
	db := postgres.NewPostgres(cfg.DB)

	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(cfg, userService, jwtService)

	businessRepo := repository.NewBusinessRepository(db)
	businessService := service.NewBusinessService(businessRepo)
	businessHandler := handler.NewBusinessHandler(cfg, businessService)

	businessHourRepo := repository.NewBusinessHourRepository(db)
	businessHourService := service.NewBusinessHourService(businessHourRepo)
	businessHourHandler := handler.NewBusinessHourHandler(businessHourService)

	likeRepository := repository.NewLikeRepository(db)
	likeService := service.NewLikeService(likeRepository)

	dealRepository := repository.NewDealRepository(db)
	dealService := service.NewDealService(dealRepository)
	dealHandler := handler.NewDealHandler(cfg, dealService, likeService, businessService)

	predictCuisineHandler := handler.NewPredictCuisineHandler(gemini.NewNoopPredictor())

	gob.Register(&model.User{})
	sessionManager := scs.New()
	sessionManager.Lifetime = 24 * time.Hour
	sessionManager.Cookie.Secure = cfg.App.Env != "development"
	sessionAdapter := gin_adapter.New(sessionManager)
	oauthService := oauth.NewOAuthService(cfg.OAUTH, cfg.App.Env, userService)
	authHandler := handler.NewAuthHandler(cfg, sessionAdapter, oauthService)

	presignedUrlHandler := handler.NewPresignedURLHandler(cfg, localStorage)

	// Middleware
	middlewareService := middleware.NewMiddlewareService(cfg, sessionAdapter, userRepo, jwtService, oauthService)

	// Start the HTTP server
	router := NewRouter(
		cfg,
		sessionAdapter,
		presignedUrlHandler,
		userHandler,
		businessHandler,
		businessHourHandler,
		dealHandler,
		authHandler,
		middlewareService,
		predictCuisineHandler,
		localUploadHandler,
		localStorage,
	)
	// Session fixture exists only in the test binary. Real middleware reloads the DB user.
	router.POST("/fixture/:name", func(c *gin.Context) {
		name := c.Param("name")
		u, err := userService.CreateNewUser(name+"@example.invalid", name)
		if err != nil {
			c.AbortWithStatus(500)
			return
		}
		sessionAdapter.Put(c, "user", u)
		c.JSON(200, u.Id)
	})
	return router, nil
}

// TestNewRouter tests NewRouter function by integrating necessary services.
func TestNewRouter(t *testing.T) {
	ctx := context.Background()
	router, err := CreateTestRouter(t, ctx)
	assert.NoError(t, err)
	assert.NotNil(t, router)
}

func TestStarterFlows(t *testing.T) {
	r, err := CreateTestRouter(t, context.Background())
	if err != nil {
		t.Fatal(err)
	}
	request := func(method, path, cookie, body string, status int) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if cookie != "" {
			req.Header.Set("Cookie", cookie)
		}
		r.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("%s %s got %d want %d", method, path, w.Code, status)
		}
		return w
	}
	cookie := func(w *httptest.ResponseRecorder) string {
		for _, c := range w.Result().Cookies() {
			if c.Name == "session" {
				return c.Name + "=" + c.Value
			}
		}
		t.Fatal("missing session cookie")
		return ""
	}
	// Redirects are inspected locally. No valid code is ever exchanged.
	start := request("GET", "/api/auth/google", "", "", 307)
	target, err := url.Parse(start.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	state := target.Query().Get("state")
	if len(state) != 64 {
		t.Fatal("missing nonce")
	}
	callback := "/api/auth/google/callback"
	request("GET", callback, cookie(start), "", 400)
	request("GET", callback+"?state=wrong", cookie(start), "", 400)
	request("GET", callback+"?state="+state, "", "", 400)
	request("POST", "/api/deal", "", "{}", 401)
	request("PUT", "/api/local-upload/key", "", "", 401)
	request("GET", "/api/deal?search=a&search=b", "", "", 400)
	assert.JSONEq(t, "[]", request("GET", "/api/deal?search=missing", "", "", 200).Body.String())
	alice := request("POST", "/fixture/alice", "", "", 200)
	bob := request("POST", "/fixture/bob", "", "", 200)
	a, b := cookie(alice), cookie(bob)
	var aid, bid string
	if json.Unmarshal(alice.Body.Bytes(), &aid) != nil || json.Unmarshal(bob.Body.Bytes(), &bid) != nil {
		t.Fatal("invalid fixture")
	}
	profile := request("GET", "/api/user/"+aid, "", "", 200)
	assert.JSONEq(t, `{"nickname":"alice","id":"`+aid+`"}`, profile.Body.String())
	// Exercise the real upload middleware and the same temporary storage
	// served by the public image route.
	var picture bytes.Buffer
	if err := png.Encode(&picture, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	key := aid + "/be21d1ae-94e3-4ea4-95f7-984f31cfa34a"
	upload := "/api/local-upload/" + key
	read := "/uploads/" + key
	request("PUT", upload, "", picture.String(), 401)
	request("PUT", upload, b, picture.String(), 403)
	request("PUT", upload, a, "not an image", 415)
	request("PUT", upload, a, strings.Repeat("x", (5<<20)+1), 413)
	request("GET", read, "", "", 404)
	request("PUT", upload, a, picture.String(), 200)
	request("PUT", upload, a, picture.String(), 409)
	assert.Equal(t, picture.Bytes(), request("GET", read, "", "", 200).Body.Bytes())

	var shop model.Business
	for _, name := range []string{"First", "Second"} {
		w := request("POST", "/api/business", a, `{"name":"`+name+`"}`, 201)
		if err := json.Unmarshal(w.Body.Bytes(), &shop); err != nil {
			t.Fatal(err)
		}
	}
	payload := `{"name":"Student lunch","userId":"` + bid + `","businessId":"` + shop.Id.String() + `","isVerified":true}`
	var deal model.Deal
	created := request("POST", "/api/deal", a, payload, 201)
	if err := json.Unmarshal(created.Body.Bytes(), &deal); err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, aid, deal.UserId.String())
	assert.False(t, deal.IsVerified)
	path := "/api/deal/" + deal.Id.String()
	request("PUT", path, b, payload, 403)
	request("PUT", path, a, strings.Replace(payload, "lunch", "dinner", 1), 200)
	assert.Contains(t, request("GET", path, "", "", 200).Body.String(), "Student dinner")
	assert.Contains(t, request("GET", "/api/deal?search=DINNER", "", "", 200).Body.String(), "Student dinner")
	likes := "/api/deal/like/" + deal.Id.String()
	request("POST", likes, b, "", 200)
	assert.JSONEq(t, `{"numLikes":1,"liked":true}`, request("GET", likes, b, "", 200).Body.String())
	request("DELETE", likes, b, "", 200)
	assert.JSONEq(t, `{"numLikes":0,"liked":false}`, request("GET", likes, b, "", 200).Body.String())
	request("POST", "/api/auth/logout", a, "", 200)
	request("PUT", upload, a, picture.String(), 401)
	request("PUT", path, a, payload, 401)
}
