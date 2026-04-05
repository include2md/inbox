package app

import (
	"context"
	"fmt"
	"time"

	"inbox/internal/cache/redis"
	"inbox/internal/config"
	"inbox/internal/natsx"
	mongorepo "inbox/internal/repository/mongo"

	"github.com/nats-io/nats.go"
	goredis "github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type App struct {
	cfg    config.Config
	nc     *nats.Conn
	mc     *mongo.Client
	rc     *goredis.Client
	cancel context.CancelFunc
}

func New(cfg config.Config) *App {
	return &App{cfg: cfg}
}

func (a *App) Start(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	a.cancel = cancel

	nc, err := nats.Connect(a.cfg.NATSURL)
	if err != nil {
		return fmt.Errorf("connect nats: %w", err)
	}
	a.nc = nc

	mc, err := mongo.Connect(ctx, options.Client().ApplyURI(a.cfg.MongoURI))
	if err != nil {
		return fmt.Errorf("connect mongo: %w", err)
	}
	a.mc = mc

	a.rc = goredis.NewClient(&goredis.Options{Addr: a.cfg.RedisAddr})
	if err := a.rc.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("connect redis: %w", err)
	}

	col := a.mc.Database(a.cfg.MongoDB).Collection("inbox_messages")
	if err := mongorepo.EnsureIndexes(ctx, col); err != nil {
		return fmt.Errorf("ensure indexes: %w", err)
	}

	repo := mongorepo.NewRepository(col)
	cache := redis.NewUnread(a.rc)
	publisher := natsx.NewPublisher(a.nc, a.cfg.Namespace)
	commandPublisher := natsx.NewCommandPublisher(a.nc)
	deps := natsx.Deps{
		Repo:             repo,
		Cache:            cache,
		Publisher:        publisher,
		CommandPublisher: commandPublisher,
		Namespace:        a.cfg.Namespace,
	}

	cmdHandler := natsx.NewCommandHandler(deps)
	if err := cmdHandler.Subscribe(a.nc); err != nil {
		return fmt.Errorf("subscribe commands: %w", err)
	}

	js, err := a.nc.JetStream()
	if err != nil {
		return fmt.Errorf("jetstream: %w", err)
	}
	if err := natsx.EnsureStream(js, a.cfg.Namespace); err != nil {
		return fmt.Errorf("ensure stream: %w", err)
	}
	consumer := natsx.NewEventConsumer(deps)
	if err := consumer.Subscribe(js); err != nil {
		return fmt.Errorf("subscribe consumer: %w", err)
	}

	return nil
}

func (a *App) Stop(ctx context.Context) error {
	if a.cancel != nil {
		a.cancel()
	}
	if a.rc != nil {
		_ = a.rc.Close()
	}
	if a.nc != nil {
		a.nc.Close()
	}
	if a.mc != nil {
		closeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		_ = a.mc.Disconnect(closeCtx)
	}
	return nil
}
