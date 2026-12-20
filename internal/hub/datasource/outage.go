package datasource

import (
	"context"
	"log/slog"
)

// Outages logs the failures of a background job once per outage of a cluster: the first failure at
// WARN, the next ones at DEBUG, and one INFO line when the cluster answers again. A cluster that is
// turned off on a schedule (at night) then logs two lines per outage, not one per try. The zero
// value is ready to use.
//
// ponytail: no lock, each job calls it from its one run loop. Add a mutex if a job runs clusters in parallel.
type Outages struct {
	down map[string]bool
}

// Failed logs err for cluster: at WARN when the cluster was up, else at DEBUG.
func (o *Outages) Failed(ctx context.Context, log *slog.Logger, msg, cluster string, err error) {
	first := !o.down[cluster]
	if o.down == nil {
		o.down = map[string]bool{}
	}
	o.down[cluster] = true
	if first {
		log.WarnContext(ctx, msg, "cluster", cluster, "err", err, "note", "next failures of this cluster are logged at DEBUG until it answers")
		return
	}
	log.DebugContext(ctx, msg, "cluster", cluster, "err", err)
}

// OK marks cluster as answering and logs msg+": cluster is back" at INFO when it was down.
func (o *Outages) OK(ctx context.Context, log *slog.Logger, msg, cluster string) {
	was := o.down[cluster]
	delete(o.down, cluster)
	if was {
		log.InfoContext(ctx, msg+": cluster is back", "cluster", cluster)
	}
}
