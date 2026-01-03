package main

import (
	cancelorder "balance-service/internal/app/cancel_order"
	finishorder "balance-service/internal/app/finish_order"
	makeorder "balance-service/internal/app/make_order"
	"balance-service/internal/config"
	reportentryrepo "balance-service/internal/infrastructure/repositories/report_entry_repo"
	serviceentryrepo "balance-service/internal/infrastructure/repositories/service_entry_repo"
	userbalancerepo "balance-service/internal/infrastructure/repositories/user_balance_repo"
	txmanager "balance-service/internal/infrastructure/tx_manager"
	httpapi "balance-service/internal/transport/http"
	ordershttp "balance-service/internal/transport/http/orders"
	userbalancehttp "balance-service/internal/transport/http/user_balance"
	reportentry "balance-service/internal/usecases/report_entry"
	userbalance "balance-service/internal/usecases/user_balance"
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	RunServer()
}

func RunServer() {
	config, err := config.Load("config/config.yaml")
	if err != nil {
		log.Fatal(err)
	}

	dsnURL := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(config.Postgres.User, config.Postgres.Password),
		Host:   fmt.Sprintf("%s:%s", config.Postgres.Host, config.Postgres.Port),
		Path:   config.Postgres.DB,
	}

	q := dsnURL.Query()
	dsnURL.RawQuery = q.Encode()

	db, err := sql.Open("pgx", dsnURL.String())
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	txManager := txmanager.NewManager(db)

	userBalanceRepo := userbalancerepo.NewUserBalanceRepo(db)
	serviceEntryRepo := serviceentryrepo.NewServiceEntryRepo(db)
	reportEntryRepo := reportentryrepo.NewReportEntryRepo(db)

	userBalanceChangeService := userbalance.NewChangeService(userBalanceRepo)
	userBalanceGetService := userbalance.NewGetService(userBalanceRepo)

	makeOrderService := makeorder.NewMakeOrderService(txManager, userBalanceRepo, serviceEntryRepo)
	cancelOrderService := cancelorder.NewCancelOrderService(txManager, userBalanceRepo, serviceEntryRepo)
	finishOrderService := finishorder.NewFinishOrderService(txManager, serviceEntryRepo, reportEntryRepo)
	getReportListService := reportentry.NewGetListService(reportEntryRepo)
	orderHandler := ordershttp.NewOrderHandler(cancelOrderService, finishOrderService, makeOrderService, getReportListService)
	userBalanceHandler := userbalancehttp.NewUserBalanceHandler(userBalanceChangeService, userBalanceGetService)

	routerDeps := httpapi.NewRouterDeps(orderHandler, userBalanceHandler)
	router := httpapi.NewRouter(routerDeps)

	server := &http.Server{
		Addr:    fmt.Sprintf("%s:%s", config.Server.Host, config.Server.Port),
		Handler: router,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()

	sdCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := server.Shutdown(sdCtx); err != nil {
		log.Println(err)
	}
}
