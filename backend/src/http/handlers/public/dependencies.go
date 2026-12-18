package public

import (
    "github.com/horizonlabs/pulsarfi-backend/src/http/response"
    "github.com/horizonlabs/pulsarfi-backend/src/repository"
    "github.com/horizonlabs/pulsarfi-backend/src/service"
    publicsvc "github.com/horizonlabs/pulsarfi-backend/src/service/public"

    "github.com/gin-gonic/gin"
)

var repos *repository.Registry

var (
    publicStockSvc *publicsvc.StockService
    publicPriceSvc *publicsvc.PriceService
    publicReserveSvc *publicsvc.ReserveService
    publicStockTransactionSvc *publicsvc.StockTransactionService
    publicStatsSvc *publicsvc.StatsService
    publicRedeemSvc *publicsvc.PublicRedeemService
    publicGovernanceSvc *publicsvc.GovernanceService
)

func ConfigureRepos(registry *repository.Registry) {
    repos = registry
}

func ConfigureServices(registry *service.Registry) {
    publicStockSvc = registry.PublicStock
    publicPriceSvc = registry.PublicPrice
    publicReserveSvc = registry.PublicReserve
    publicStockTransactionSvc = registry.PublicStockTransaction
    publicStatsSvc = registry.PublicStats
    publicRedeemSvc = registry.PublicRedeem
    publicGovernanceSvc = registry.PublicGovernance
}

func ensureRepos(c *gin.Context) bool {
    if repos == nil {
        response.InternalError(c, "repos not configured")
        return false
    }

    return true
}

func ensureService(c *gin.Context, configuredService any) bool {
    if configuredService == nil {
        response.InternalError(c, "service not configured")
        return false
    }

    return true
}
