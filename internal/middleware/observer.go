package middleware

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Observer struct {
	log *zap.Logger
	now func() time.Time
}

func NewObserver(log *zap.Logger) Observer {
	return Observer{log: log, now: time.Now}
}

func (o Observer) Trace() gin.HandlerFunc {
	return func(exchange *gin.Context) {
		opened := o.now()
		exchange.Next()
		fields := []zap.Field{
			zap.String("correlation", CurrentRequestID(exchange)),
			zap.String("operation", exchange.Request.Method+" "+exchange.FullPath()),
			zap.Int("http_status", exchange.Writer.Status()),
			zap.Int("response_bytes", exchange.Writer.Size()),
			zap.Duration("elapsed", o.now().Sub(opened)),
		}
		if len(exchange.Errors) > 0 {
			fields = append(fields, zap.Int("handled_errors", len(exchange.Errors)))
		}
		o.log.Info("quality exchange completed", fields...)
	}
}

func (o Observer) Recover() gin.HandlerFunc {
	return gin.CustomRecovery(func(exchange *gin.Context, recovered any) {
		o.log.Error("quality exchange recovered", zap.String("correlation", CurrentRequestID(exchange)), zap.Any("panic_value", recovered))
		exchange.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": gin.H{
			"code": "INTERNAL_ERROR", "message": "internal server error", "fields": gin.H{}, "request_id": CurrentRequestID(exchange),
		}})
	})
}
