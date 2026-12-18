package public

import (
    "github.com/horizonlabs/pulsarfi-backend/src/auth"
    publicHandler "github.com/horizonlabs/pulsarfi-backend/src/http/handlers/public"
    usermw "github.com/horizonlabs/pulsarfi-backend/src/http/middleware/user"

    "github.com/gin-gonic/gin"
)

func RegisterRoutes(routerGroup *gin.RouterGroup, jwtConfig auth.Config) {
    routerGroup.GET("/stocks", publicHandler.ListStocksHandler)
    routerGroup.GET("/stock-transactions", publicHandler.ListStockTransactionsHandler)
    routerGroup.POST("/stock-transactions", usermw.Auth(jwtConfig), publicHandler.RecordSwapHandler)
    routerGroup.POST("/stock-transactions/transfers", usermw.Auth(jwtConfig), publicHandler.RecordTransferHandler)
    routerGroup.POST("/wallet-verifications", usermw.Auth(jwtConfig), publicHandler.SubmitWalletVerificationHandler)
    routerGroup.GET("/reserves", publicHandler.GetReservesHandler)
    routerGroup.GET("/prices/:ticker", publicHandler.GetStockPriceHandler)
    routerGroup.GET("/prices/:ticker/history", publicHandler.GetStockHistoryHandler)
    routerGroup.GET("/stats", publicHandler.GetStatsHandler)
    routerGroup.POST("/redeem-requests", usermw.Auth(jwtConfig), publicHandler.RecordRedeemHandler)
    routerGroup.GET("/redeem-requests", publicHandler.ListUserRedeemsHandler)
    routerGroup.GET("/governance/pending", publicHandler.GetPendingGovernanceHandler)
}
