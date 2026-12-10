package embedded

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ethermeta-org/ultimateAdmin/server/controller"
	"github.com/ethermeta-org/ultimateAdmin/server/global"
	"github.com/ethermeta-org/ultimateAdmin/server/initialize"
	"github.com/ethermeta-org/ultimateAdmin/server/utils"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

const (
	defaultListenAddress  = ":8080"
	httpReadHeaderTimeout = 5 * time.Second
	httpIdleTimeout       = 60 * time.Second
	defaultStopTimeout    = 5 * time.Second
)

var (
	ginModeOnce    sync.Once
	activeInstance atomic.Bool
)

type Instance struct {
	opts          Options
	provider      controller.ControllerProvider
	hub           *controller.Hub
	db            *gorm.DB
	handler       http.Handler
	routerCleanup func() error
	httpSrv       *http.Server
	listener      net.Listener

	mu       sync.Mutex
	started  bool
	stopping atomic.Bool
	wg       sync.WaitGroup
}

func New(opts Options) (*Instance, error) {
	if opts.ListenAddress == "" {
		opts.ListenAddress = defaultListenAddress
	}
	if opts.DataDir == "" {
		return nil, fmt.Errorf("admin: DataDir is required")
	}
	if opts.TLSEnabled && (opts.TLSCertFile == "" || opts.TLSKeyFile == "") {
		return nil, fmt.Errorf("admin: TLSCertFile and TLSKeyFile are required when TLSEnabled is true")
	}
	provider := opts.Provider
	if provider == nil {
		provider = controller.NewMockProvider(opts.NodeName)
	}
	return &Instance{
		opts:     opts,
		provider: provider,
	}, nil
}

func (i *Instance) Start() error {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.started {
		return nil
	}
	if !activeInstance.CompareAndSwap(false, true) {
		return fmt.Errorf("admin: another embedded instance is already active")
	}

	ginModeOnce.Do(func() {
		gin.SetMode(gin.ReleaseMode)
	})

	db, err := bootstrapSystem(i.opts)
	if err != nil {
		activeInstance.Store(false)
		return err
	}
	i.db = db
	i.stopping.Store(false)

	hub := controller.NewHub(i.provider, controller.HubOptions{})

	engine, cleanupRouter, err := initialize.Routers(i.opts.WebDir, hub.RegisterRoutes)
	if err != nil {
		i.cleanupStartFailureLocked()
		return err
	}
	i.handler = engine
	i.routerCleanup = cleanupRouter

	lis, err := net.Listen("tcp", i.opts.ListenAddress)
	if err != nil {
		i.cleanupStartFailureLocked()
		return fmt.Errorf("admin listen %s: %w", i.opts.ListenAddress, err)
	}
	if i.opts.TLSEnabled {
		cert, err := tls.LoadX509KeyPair(i.opts.TLSCertFile, i.opts.TLSKeyFile)
		if err != nil {
			_ = lis.Close()
			i.cleanupStartFailureLocked()
			return fmt.Errorf("admin load tls keypair: %w", err)
		}
		lis = tls.NewListener(lis, &tls.Config{
			MinVersion:   tls.VersionTLS12,
			Certificates: []tls.Certificate{cert},
		})
	}
	hub.Start()
	i.hub = hub
	i.listener = lis

	i.httpSrv = &http.Server{
		Addr:              lis.Addr().String(),
		Handler:           engine,
		ReadHeaderTimeout: httpReadHeaderTimeout,
		IdleTimeout:       httpIdleTimeout,
	}
	i.started = true

	i.wg.Add(1)
	go func() {
		defer i.wg.Done()
		err := i.httpSrv.Serve(lis)
		if err != nil && !errors.Is(err, http.ErrServerClosed) && !i.stopping.Load() {
			if global.GVA_LOG != nil {
				global.GVA_LOG.Error("admin http server stopped unexpectedly", zap.Error(err))
			}
			if i.opts.OnFatal != nil {
				i.opts.OnFatal(fmt.Errorf("admin http serve: %w", err))
			}
		}
	}()

	return nil
}

func (i *Instance) Stop(ctx context.Context) error {
	i.mu.Lock()
	if !i.started {
		i.mu.Unlock()
		return nil
	}
	i.stopping.Store(true)
	srv := i.httpSrv
	hub := i.hub
	i.httpSrv = nil
	i.hub = nil
	i.listener = nil
	i.started = false
	i.mu.Unlock()

	if ctx == nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(context.Background(), defaultStopTimeout)
		defer cancel()
	}

	var errs []error
	if srv != nil {
		if err := srv.Shutdown(ctx); err != nil {
			errs = append(errs, err)
			// Force-close active connections so DB teardown cannot race live handlers.
			_ = srv.Close()
		}
	}
	if hub != nil {
		hub.Stop()
	}
	i.wg.Wait()

	if global.BlackCache != nil {
		global.BlackCache.Stop()
	}

	i.mu.Lock()
	if err := i.closeRouterLocked(); err != nil {
		errs = append(errs, err)
	}
	if err := i.cleanupDBLocked(); err != nil {
		errs = append(errs, err)
	}
	i.mu.Unlock()
	activeInstance.Store(false)
	return errors.Join(errs...)
}

func (i *Instance) cleanupStartFailureLocked() {
	_ = i.closeRouterLocked()
	if global.BlackCache != nil {
		global.BlackCache.Stop()
	}
	_ = i.cleanupDBLocked()
	activeInstance.Store(false)
}

func (i *Instance) closeRouterLocked() error {
	if i.routerCleanup == nil {
		return nil
	}
	err := i.routerCleanup()
	i.routerCleanup = nil
	return err
}

func (i *Instance) cleanupDBLocked() error {
	utils.ResetCasbin()
	var err error
	if i.db != nil {
		if sqlDB, dbErr := i.db.DB(); dbErr == nil && sqlDB != nil {
			err = sqlDB.Close()
		}
		i.db = nil
	}
	global.GVA_DB = nil
	return err
}

func (i *Instance) Addr() string {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.listener == nil {
		return ""
	}
	return i.listener.Addr().String()
}

func (i *Instance) Handler() http.Handler {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.handler
}
