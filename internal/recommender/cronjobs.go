package recommender

import (
	"maps"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/kerf-dev/kerf/internal/hub/hubapi"
)

// cronPods maps CronJob pods to their CronJob. The recommender reads it once per load with an
// instant query (Queries.CronJobPods) and joins the per-pod range results of these pods in Go,
// so its range queries do not carry the Job-to-CronJob join (Queries.NoCronJobs).
type cronPods map[podKey]string

type podKey struct{ namespace, pod string }

func newCronPods(res []VectorSample) cronPods {
	c := cronPods{}
	for _, r := range res {
		ns, pod, cronJob := r.Labels["namespace"], r.Labels["pod"], r.Labels["workload"]
		if ns != "" && pod != "" && cronJob != "" {
			c[podKey{ns, pod}] = cronJob
		}
	}
	return c
}

// cronPodRegexBytes bounds the pod regex of one query: VictoriaMetrics rejects queries longer than
// -search.maxQueryLen (16 KiB by default).
const cronPodRegexBytes = 8 << 10

// regexps returns pod-name regexes that together match every pod of c, each at most
// cronPodRegexBytes long (one query per regex). A pod named after its CronJob
// (<cronjob>-<schedule>-<suffix>) matches by prefix, so the regex has one term per CronJob; any
// other pod (a Job created by hand from the CronJob) matches by its exact name. A regex can match
// pods of other workloads with the same prefix: aggregate drops them.
func (c cronPods) regexps() []string {
	terms := map[string]bool{}
	for k, cronJob := range c {
		if strings.HasPrefix(k.pod, cronJob+"-") {
			terms[regexp.QuoteMeta(cronJob)+"-.+"] = true
		} else {
			terms[regexp.QuoteMeta(k.pod)] = true
		}
	}
	var out []string
	cur := ""
	for _, t := range slices.Sorted(maps.Keys(terms)) {
		if cur != "" && len(cur)+1+len(t) > cronPodRegexBytes {
			out = append(out, cur)
			cur = ""
		}
		if cur != "" {
			cur += "|"
		}
		cur += t
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

// aggregate maps per-pod series (labels cluster, namespace, pod and others such as container) of
// CronJob pods to their CronJob and aggregates them per step with agg: max, sum, avg or count, the
// aggregation of the PromQL join it replaces. The result has the labels of that join: pod is
// replaced by workload_kind and workload. Series of other pods are dropped.
func (c cronPods) aggregate(rows []Series, agg string) []Series {
	type acc struct {
		t time.Time
		v float64
		n int
	}
	type group struct {
		labels Labels
		at     map[int64]*acc
	}
	groups := map[string]*group{}
	for _, r := range rows {
		cronJob, ok := c[podKey{r.Labels["namespace"], r.Labels["pod"]}]
		if !ok {
			continue
		}
		l := Labels{"workload_kind": hubapi.KindCronJob, "workload": cronJob}
		for k, v := range r.Labels {
			if k != "pod" {
				l[k] = v
			}
		}
		key := labelKey(l)
		g := groups[key]
		if g == nil {
			g = &group{labels: l, at: map[int64]*acc{}}
			groups[key] = g
		}
		for _, s := range r.Samples {
			a := g.at[s.T.UnixNano()]
			switch {
			case a == nil:
				g.at[s.T.UnixNano()] = &acc{t: s.T, v: s.V, n: 1}
			case agg == "max":
				a.v, a.n = max(a.v, s.V), a.n+1
			default:
				a.v, a.n = a.v+s.V, a.n+1
			}
		}
	}
	out := make([]Series, 0, len(groups))
	for _, key := range slices.Sorted(maps.Keys(groups)) {
		g := groups[key]
		s := Series{Labels: g.labels, Samples: make([]Sample, 0, len(g.at))}
		for _, a := range g.at {
			v := a.v
			switch agg {
			case "avg":
				v /= float64(a.n)
			case "count":
				v = float64(a.n)
			}
			s.Samples = append(s.Samples, Sample{T: a.t, V: v})
		}
		sort.Slice(s.Samples, func(i, j int) bool { return s.Samples[i].T.Before(s.Samples[j].T) })
		out = append(out, s)
	}
	return out
}

func labelKey(l Labels) string {
	var b strings.Builder
	for _, k := range slices.Sorted(maps.Keys(l)) {
		b.WriteString(k + "\x00" + l[k] + "\x00")
	}
	return b.String()
}
