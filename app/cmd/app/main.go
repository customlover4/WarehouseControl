package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"warehouse/internal/service"
	"warehouse/internal/storage"
	"warehouse/internal/storage/postgres"
	"warehouse/internal/web"

	"github.com/gin-gonic/gin"
	"github.com/wb-go/wbf/config"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"
)

var (
	PostgresConn = "postgres://dev:qqq@localhost:5432/test?sslmode=disable"
	Port         = "80"
	ConfigPath   = "../config/config.yml"
	JWTSecret    = []byte("sklgj;sSIEORUG")
	Debug        = "true"
)

func main() {
	zlog.Init()
	env()

	if Debug == "false" {
		gin.SetMode(gin.ReleaseMode)
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	cfg := config.New()
	cfg.Load(ConfigPath, "", "")

	pg := postgres.New(PostgresConn)
	str := storage.New(pg)
	srv := service.New(str, JWTSecret)

	var mode string = gin.DebugMode
	if Debug == "false" {
		mode = gin.ReleaseMode
	}

	router := ginext.New(mode)
	web.SetRoutes(router, srv)

	rt, wt := timeouts(cfg)

	listener, err := net.Listen("tcp", ":"+Port)
	if err != nil {
		panic(err)
	}

	server := http.Server{
		Handler:      router,
		ReadTimeout:  rt,
		WriteTimeout: wt,
	}

	go func() {
		if err := server.Serve(listener); err != nil {
			if !errors.Is(err, http.ErrServerClosed) {
				zlog.Logger.Error().Err(fmt.Errorf("%s: %w", "main", err)).
					Send()
				sig <- syscall.SIGINT
			}
		}
	}()
	zlog.Logger.Info().Msg("server started")
	<-sig
	zlog.Logger.Info().Msg("shutdown. wait...")
	_ = server.Shutdown(context.Background())
	time.Sleep(time.Second)

	srv.Shutdown()
	str.Shutdown()
}

func env() {
	var tmp string

	tmp = os.Getenv("DEBUG")
	if tmp != "" {
		Debug = tmp
	}
	tmp = ""

	tmp = os.Getenv("PORT")
	if tmp != "" {
		Port = tmp
	}
	tmp = ""

	tmp = os.Getenv("POSTGRES_CONN")
	if tmp != "" {
		PostgresConn = tmp
	}
	tmp = ""

	tmp = os.Getenv("CONFIG_PATH")
	if tmp != "" {
		ConfigPath = tmp
	}
	tmp = ""

	tmp = os.Getenv("JWT_SECRET")
	if tmp != "" {
		JWTSecret = []byte(tmp)
	}
	tmp = ""
}

func timeouts(cfg *config.Config) (rt, wt time.Duration) {
	var err error

	rtTMP := cfg.GetString("read_timeout")
	rt, err = time.ParseDuration(rtTMP)
	if err != nil {
		panic(err)
	}

	wtTMP := cfg.GetString("write_timeout")
	wt, err = time.ParseDuration(wtTMP)
	if err != nil {
		panic(err)
	}

	return
}
