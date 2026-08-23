// Command occupyreview 是「野外样地占据模型假设审查台」的入口。
// 支持 --addr / --db / --smoke-test / --demo 参数。
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"

	"task178-occupyreview/internal/httpapi"
	"task178-occupyreview/internal/service"
	"task178-occupyreview/internal/store"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	dbPath := flag.String("db", "occupyreview.db", "SQLite database path")
	smoke := flag.Bool("smoke-test", false, "run end-to-end self check and exit")
	demo := flag.Bool("demo", false, "load demo dataset on startup")
	flag.Parse()

	if *smoke {
		if err := service.SmokeTest(context.Background(), *dbPath); err != nil {
			log.Fatalf("smoke-test FAILED: %v", err)
		}
		fmt.Println("smoke-test PASSED")
		return
	}

	st, err := store.Open(*dbPath)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	defer st.Close()

	svc := service.New(st)
	if *demo {
		if err := loadDemo(context.Background(), svc); err != nil {
			log.Fatalf("load demo: %v", err)
		}
	}

	srv := &http.Server{
		Addr:              *addr,
		Handler:           httpapi.New(svc).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("occupyreview listening on %s (db=%s)", *addr, *dbPath)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server: %v", err)
	}
}

// loadDemo 加载一份小型演示数据（与 smoke 场景同构但独立成库）。
func loadDemo(ctx context.Context, svc *service.Service) error {
	return demoSeed(ctx, svc)
}
