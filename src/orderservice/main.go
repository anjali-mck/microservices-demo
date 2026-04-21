package main

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"os"
	"time"

	"cloud.google.com/go/profiler"
	"contrib.go.opencensus.io/exporter/jaeger"
	"contrib.go.opencensus.io/exporter/stackdriver"
	_ "github.com/lib/pq"
	"github.com/sirupsen/logrus"
	"go.opencensus.io/plugin/ocgrpc"
	"go.opencensus.io/stats/view"
	"go.opencensus.io/trace"
	"google.golang.org/grpc"

	pb "github.com/GoogleCloudPlatform/microservices-demo/src/orderservice/genproto"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

const (
	defaultPort = "5250"
	serviceName = "orderservice"
)

var log *logrus.Logger

func init() {
	log = logrus.New()
	log.Level = logrus.DebugLevel
	log.Formatter = &logrus.JSONFormatter{
		FieldMap: logrus.FieldMap{
			logrus.FieldKeyTime:  "timestamp",
			logrus.FieldKeyLevel: "severity",
			logrus.FieldKeyMsg:   "message",
		},
		TimestampFormat: time.RFC3339Nano,
	}
	log.Out = os.Stdout
}

func main() {
	if os.Getenv("DISABLE_TRACING") == "" {
		log.Info("Tracing enabled.")
		go initTracing()
	} else {
		log.Info("Tracing disabled.")
	}

	if os.Getenv("DISABLE_PROFILER") == "" {
		log.Info("Profiling enabled.")
		go initProfiling(serviceName, "1.0.0")
	} else {
		log.Info("Profiling disabled.")
	}

	port := defaultPort
	if os.Getenv("PORT") != "" {
		port = os.Getenv("PORT")
	}

	dbConnStr := os.Getenv("DATABASE_URL")
	if dbConnStr == "" {
		dbConnStr = "postgres://orderservice:orderservice@localhost:5432/orderservice?sslmode=disable"
	}

	db, err := sql.Open("postgres", dbConnStr)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		log.Fatalf("failed to ping database: %v", err)
	}
	log.Info("connected to PostgreSQL")

	if err := runMigrations(db); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}
	log.Info("database migrations complete")

	svc := &orderService{db: db}

	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", port))
	if err != nil {
		log.Fatal(err)
	}

	var srv *grpc.Server
	if os.Getenv("DISABLE_STATS") == "" {
		log.Info("Stats enabled.")
		srv = grpc.NewServer(grpc.StatsHandler(&ocgrpc.ServerHandler{}))
	} else {
		log.Info("Stats disabled.")
		srv = grpc.NewServer()
	}

	pb.RegisterOrderServiceServer(srv, svc)
	healthpb.RegisterHealthServer(srv, &healthChecker{db: db})
	log.Infof("starting to listen on tcp: %q", lis.Addr().String())
	err = srv.Serve(lis)
	log.Fatal(err)
}

func runMigrations(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS orders (
		order_id           VARCHAR(36) PRIMARY KEY,
		user_id            VARCHAR(36) NOT NULL,
		email              VARCHAR(255) NOT NULL DEFAULT '',
		status             INTEGER NOT NULL DEFAULT 1,
		shipping_tracking_id VARCHAR(255) NOT NULL DEFAULT '',
		tracking_url       VARCHAR(1024) NOT NULL DEFAULT '',
		shipping_cost_units     BIGINT NOT NULL DEFAULT 0,
		shipping_cost_nanos     INTEGER NOT NULL DEFAULT 0,
		shipping_cost_currency  VARCHAR(3) NOT NULL DEFAULT 'USD',
		street_address     VARCHAR(255) NOT NULL DEFAULT '',
		city               VARCHAR(100) NOT NULL DEFAULT '',
		state              VARCHAR(100) NOT NULL DEFAULT '',
		country            VARCHAR(100) NOT NULL DEFAULT '',
		zip_code           INTEGER NOT NULL DEFAULT 0,
		payment_method     VARCHAR(100) NOT NULL DEFAULT '',
		transaction_id     VARCHAR(255) NOT NULL DEFAULT '',
		subtotal_units     BIGINT NOT NULL DEFAULT 0,
		subtotal_nanos     INTEGER NOT NULL DEFAULT 0,
		total_units        BIGINT NOT NULL DEFAULT 0,
		total_nanos        INTEGER NOT NULL DEFAULT 0,
		currency_code      VARCHAR(3) NOT NULL DEFAULT 'USD',
		created_at         BIGINT NOT NULL,
		updated_at         BIGINT NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_orders_user_id ON orders(user_id);
	CREATE INDEX IF NOT EXISTS idx_orders_created_at ON orders(created_at);

	CREATE TABLE IF NOT EXISTS order_items (
		id                 SERIAL PRIMARY KEY,
		order_id           VARCHAR(36) NOT NULL REFERENCES orders(order_id),
		product_id         VARCHAR(255) NOT NULL,
		quantity           INTEGER NOT NULL,
		cost_units         BIGINT NOT NULL DEFAULT 0,
		cost_nanos         INTEGER NOT NULL DEFAULT 0,
		cost_currency      VARCHAR(3) NOT NULL DEFAULT 'USD'
	);
	CREATE INDEX IF NOT EXISTS idx_order_items_order_id ON order_items(order_id);

	CREATE TABLE IF NOT EXISTS status_history (
		id                 SERIAL PRIMARY KEY,
		order_id           VARCHAR(36) NOT NULL REFERENCES orders(order_id),
		status             INTEGER NOT NULL,
		timestamp          BIGINT NOT NULL,
		reason             VARCHAR(255) NOT NULL DEFAULT ''
	);
	CREATE INDEX IF NOT EXISTS idx_status_history_order_id ON status_history(order_id);
	`
	_, err := db.Exec(schema)
	return err
}

type healthChecker struct {
	healthpb.UnimplementedHealthServer
	db *sql.DB
}

func (h *healthChecker) Check(ctx context.Context, req *healthpb.HealthCheckRequest) (*healthpb.HealthCheckResponse, error) {
	if err := h.db.PingContext(ctx); err != nil {
		return &healthpb.HealthCheckResponse{Status: healthpb.HealthCheckResponse_NOT_SERVING}, nil
	}
	return &healthpb.HealthCheckResponse{Status: healthpb.HealthCheckResponse_SERVING}, nil
}

func initJaegerTracing() {
	svcAddr := os.Getenv("JAEGER_SERVICE_ADDR")
	if svcAddr == "" {
		log.Info("jaeger initialization disabled.")
		return
	}
	exporter, err := jaeger.NewExporter(jaeger.Options{
		Endpoint: fmt.Sprintf("http://%s", svcAddr),
		Process: jaeger.Process{
			ServiceName: serviceName,
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	trace.RegisterExporter(exporter)
	log.Info("jaeger initialization completed.")
}

func initStats(exporter *stackdriver.Exporter) {
	view.SetReportingPeriod(60 * time.Second)
	view.RegisterExporter(exporter)
	if err := view.Register(ocgrpc.DefaultServerViews...); err != nil {
		log.Warn("Error registering default server views")
	} else {
		log.Info("Registered default server views")
	}
}

func initStackdriverTracing() {
	for i := 1; i <= 3; i++ {
		exporter, err := stackdriver.NewExporter(stackdriver.Options{})
		if err != nil {
			log.Infof("failed to initialize stackdriver exporter: %+v", err)
		} else {
			trace.RegisterExporter(exporter)
			log.Info("registered Stackdriver tracing")
			initStats(exporter)
			return
		}
		d := time.Second * 10 * time.Duration(i)
		log.Infof("sleeping %v to retry initializing Stackdriver exporter", d)
		time.Sleep(d)
	}
	log.Warn("could not initialize Stackdriver exporter after retrying, giving up")
}

func initTracing() {
	initJaegerTracing()
	initStackdriverTracing()
}

func initProfiling(service, version string) {
	for i := 1; i <= 3; i++ {
		if err := profiler.Start(profiler.Config{
			Service:        service,
			ServiceVersion: version,
		}); err != nil {
			log.Warnf("failed to start profiler: %+v", err)
		} else {
			log.Info("started Stackdriver profiler")
			return
		}
		d := time.Second * 10 * time.Duration(i)
		log.Infof("sleeping %v to retry initializing Stackdriver profiler", d)
		time.Sleep(d)
	}
	log.Warn("could not initialize Stackdriver profiler after retrying, giving up")
}
