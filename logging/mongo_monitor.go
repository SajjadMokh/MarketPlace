package logging

import (
	"context"

	"go.mongodb.org/mongo-driver/event"
	"go.uber.org/zap"
)

func NewMongoMonitor(logger *zap.SugaredLogger) *event.CommandMonitor {
	return &event.CommandMonitor{
		Started: func(ctx context.Context, evt *event.CommandStartedEvent) {
			logger.Debugw("mongo command started",
				"command_name", evt.CommandName,
				"database", evt.DatabaseName,
				"request_id", evt.RequestID,
				"connection_id", evt.ConnectionID,
			)
		},

		Succeeded: func(ctx context.Context, evt *event.CommandSucceededEvent) {
			logger.Debugw("mongo command succeeded",
				"command_name", evt.CommandName,
				"duration_ms", evt.DurationNanos/1e6,
				"mongo_request_id", evt.RequestID,
				"connection_id", evt.ConnectionID,
			)
		},

		Failed: func(ctx context.Context, evt *event.CommandFailedEvent) {
			logger.Errorw("mongo command failed",
				"command_name", evt.CommandName,
				"duration_ms", evt.DurationNanos/1e6,
				"request_id", evt.RequestID,
				"connection_id", evt.ConnectionID,
				"error", evt.Failure,
			)
		},
	}
}
