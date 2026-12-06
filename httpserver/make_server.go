package httpserver

import (
	"context"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"github.com/ericls/imgdd/captcha"
	"github.com/ericls/imgdd/db"
	"github.com/ericls/imgdd/email"
	"github.com/ericls/imgdd/graph"
	"github.com/ericls/imgdd/httpserver/persister"
	"github.com/ericls/imgdd/identity"
	"github.com/ericls/imgdd/image"
	"github.com/ericls/imgdd/ratelimit"
	"github.com/ericls/imgdd/storage"
	"github.com/ericls/imgdd/utils"
	"github.com/redis/go-redis/v9"

	"github.com/99designs/gqlgen/graphql"
	gqlgenHandler "github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
	"github.com/vektah/gqlparser/v2/ast"
)

func mountStatic(r *mux.Router, dir fs.FS) {
	fileServer := http.FileServer(http.FS(dir))
	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", fileServer))
}

func makeGqlServer(es graphql.ExecutableSchema) *gqlgenHandler.Server {
	srv := gqlgenHandler.New(es)

	srv.AddTransport(transport.Options{})
	srv.AddTransport(transport.GET{})
	srv.AddTransport(transport.POST{})
	srv.AddTransport(transport.MultipartForm{})

	srv.SetQueryCache(lru.New[*ast.QueryDocument](1000))

	srv.Use(extension.Introspection{})
	srv.Use(extension.AutomaticPersistedQuery{
		Cache: lru.New[string](100),
	})

	return srv
}

func MakeServer(
	conf *HttpServerConfigDef,
	dbConf *db.DBConfigDef,
	storageConf *storage.StorageConfigDef,
	emailConf *email.EmailConfigDef,
	cleanupConf *storage.CleanupConfig,
	deleteExpiredImagesConf *image.DeleteExpiredImagesConfig,
) *http.Server {

	conn := db.GetConnection(dbConf)
	db.PopulateBuiltInRoles(dbConf)

	appRouter := mux.NewRouter()
	appRouter.StrictSlash(true)
	sessionHeaderName := "x-session-token"
	sessionPersister := persister.NewSessionPersister(conf.RedisURIForSession, nil, nil, &sessionHeaderName)
	appRouter.Use(sessionPersister.Middleware)
	appRouter.Use(RWContextMiddleware) // This should come after SessionMiddleware

	identityRepo := identity.NewDBIdentityRepo(conn)
	storageDefRepo := storageConf.MakeStorageDefRepo()
	storedImageRepo := storage.NewDBStoredImageRepo(conn)
	imageRepo := image.NewDBImageRepo(conn)
	imageRelRepo := image.NewDBImageRelationshipRepo(conn)
	appRouter.Use(graph.NewLoadersMiddleware(identityRepo, storageDefRepo, storedImageRepo, imageRepo, imageRelRepo))
	identityManager := NewIdentityManager(identityRepo, sessionPersister)

	getEmailBackend := func(c context.Context) email.EmailBackend {
		backend, err := email.GetEmailBackendFromConfig(emailConf)
		if err != nil {
			panic(err)
		}
		return backend
	}

	captchaClient := captcha.MakeClient(conf.CaptchaProvider, conf.RecaptchaServerKey, conf.TurnstileSecretKey)

	gqlResolver := NewGqlResolver(
		conn,
		identityManager,
		storageDefRepo,
		storedImageRepo,
		imageRepo,
		imageRelRepo,
		conf.ImageDomain,
		conf.DefaultURLFormat,
		getEmailBackend,
		conf.SessionKey,
		captchaClient,
		conf.AllowNewUser,
		conf.ImageMaxUploadBytes,
		conf.GuestImageMaxUploadBytes,
	)

	uploadLimiter := ratelimit.NewRateLimiter(5, 5)
	go uploadLimiter.Cleanup()
	// Images uploaded with an API key, per organization user: a run's worth
	// of screenshots at once, then one every two seconds.
	apiKeyUploadLimiter := ratelimit.NewRateLimiter(0.5, 60)
	go apiKeyUploadLimiter.Cleanup()
	// Keyed by organization user: creating albums needs an API key or a
	// session.
	createAlbumLimiter := ratelimit.NewRateLimiter(1, 30)
	go createAlbumLimiter.Cleanup()
	albumEditLimiter := ratelimit.NewRateLimiter(5, 60)
	go albumEditLimiter.Cleanup()
	// GraphQL shares the album limiters, so a user has one budget for
	// creating and changing albums, whichever API they use.
	gqlResolver.AlbumCreateLimiter = createAlbumLimiter
	gqlResolver.AlbumEditLimiter = albumEditLimiter
	// Separate from edits, so paging through albums never uses up the
	// budget for changing them.
	listAlbumsLimiter := ratelimit.NewRateLimiter(5, 60)
	go listAlbumsLimiter.Cleanup()

	if cleanupConf != nil && cleanupConf.Enabled {
		redisClient := redis.NewClient(&redis.Options{
			Addr: strings.TrimPrefix(conf.RedisURI, "redis://"),
		})
		lock := utils.NewRedisLock(redisClient, "cleanup_stored_image", 1200*time.Second)
		go storage.RunCleanupTask(lock, storedImageRepo, storageDefRepo, cleanupConf.Interval)
	}

	if deleteExpiredImagesConf != nil && deleteExpiredImagesConf.Enabled {
		redisClient := redis.NewClient(&redis.Options{
			Addr: strings.TrimPrefix(conf.RedisURI, "redis://"),
		})
		lock := utils.NewRedisLock(redisClient, "delete_expired_images", 2*deleteExpiredImagesConf.Interval)
		go image.RunDeleteExpiredImagesTask(lock, imageRepo, deleteExpiredImagesConf.Interval)
	}

	graphqlServer := captcha.MakeHttpMiddleware()(makeGqlServer(
		graph.NewExecutableSchema(
			NewGraphConfig(gqlResolver),
		),
	))

	appRouter.Use(identityManager.Middleware)

	if conf.EnableGqlPlayground {
		appRouter.Handle("/gql_playground", playground.Handler("IMGDD GraphQL", "/query"))
	}
	appRouter.Handle("/query", graphqlServer)
	appRouter.Handle("/upload", makeUploadHandler(conf, identityManager, storageDefRepo, imageRepo, uploadLimiter))

	mountStatic(appRouter, conf.StaticFS)
	appRouter.PathPrefix("/").HandlerFunc(makeAppHandler(
		withSiteName(conf.SiteName),
		withSiteTitle(conf.SiteTitle),
		withTemplateFS(conf.TemplatesFS),
		withSessionHeaderName(sessionHeaderName),
		withSessionUseCookie(sessionHeaderName == ""),
		withCaptchaProvider(conf.CaptchaProvider),
		withRecaptchaClientKey(conf.RecaptchaClientKey),
		withTurnstileSiteKey(conf.TurnstileSiteKey),
		withCustomCSS(conf.CustomCSS),
		withCustomJS(conf.CustomJS),
		withGoogleAnalyticsID(conf.GoogleAnalyticsID),
	))

	rootRouter := mux.NewRouter()
	imageResponseCache := newImageResponseCache(conf.ImageCacheMaxBytes, conf.ImageCacheMaxFileBytes)
	imageCORS := makeImageCORSMiddleware(conf.WebUIOrigins)
	rootRouter.PathPrefix("/image/").Handler(imageCORS(makeImageHandler(storageDefRepo, storedImageRepo, imageResponseCache)))
	rootRouter.PathPrefix("/direct").Handler(imageCORS(makeDirectImageHandler(storageDefRepo, imageResponseCache)))
	mountImageRedirectRoutes(rootRouter, conf.WebUIHost, storageDefRepo, storedImageRepo)
	// The API authenticates with API keys only, so it is mounted outside of
	// appRouter and its session middleware.
	rootRouter.Handle(apiCreateImagesPath, makeAPICreateImagesHandler(conf, identityRepo, storageDefRepo, imageRepo, uploadLimiter, apiKeyUploadLimiter))
	rootRouter.Handle(apiCreateAlbumPath, makeAPICreateAlbumHandler(conf, identityRepo, imageRepo, createAlbumLimiter))
	rootRouter.Handle(apiAddImagesToAlbumPath, makeAPIAddImagesToAlbumHandler(conf, identityRepo, imageRepo, albumEditLimiter))
	rootRouter.Handle(apiRemoveImagesFromAlbumPath, makeAPIRemoveImagesFromAlbumHandler(conf, identityRepo, imageRepo, albumEditLimiter))
	rootRouter.Handle(apiListAlbumsPath, makeAPIListAlbumsHandler(conf, identityRepo, imageRepo, listAlbumsLimiter))
	rootRouter.Handle(apiDocsMarkdownPath, makeAPIDocsMarkdownHandler(conf))
	rootRouter.Handle(llmsTxtPath, makeLlmsTxtHandler(conf))
	rootRouter.PathPrefix("/").Handler(appRouter)

	srv := &http.Server{
		Handler: LoggerMiddleware(
			handlers.RecoveryHandler()(rootRouter),
		),
		Addr:         conf.Bind,
		WriteTimeout: time.Duration(conf.WriteTimeout) * time.Second,
		ReadTimeout:  time.Duration(conf.ReadTimeout) * time.Second,
	}
	return srv
}
