package dashboards

import "strings"

func networkSockstat() section {
	return collapsed(row(342, "Network Sockstat", 35),
		graph(63, "Sockstat TCP", at(0, 36, 12, 10)).
			Targets(targets(
				sockGauge("node_sockstat_TCP_alloc", "TCP_alloc - Allocated sockets"),
				sockGauge("node_sockstat_TCP_inuse", "TCP_inuse - Tcp sockets currently in use"),
				sockGauge("node_sockstat_TCP_mem", "TCP_mem - Used memory for tcp").Hide(true),
				sockGauge("node_sockstat_TCP_orphan", "TCP_orphan - Orphan sockets"),
				sockGauge("node_sockstat_TCP_tw", "TCP_tw - Sockets wating close"),
			)),
		graph(124, "Sockstat UDP", at(12, 36, 12, 10)).
			Targets(targets(
				sockGauge("node_sockstat_UDPLITE_inuse", "UDPLITE_inuse - Udplite sockets currently in use"),
				sockGauge("node_sockstat_UDP_inuse", "UDP_inuse - Udp sockets currently in use"),
				sockGauge("node_sockstat_UDP_mem", "UDP_mem - Used memory for udp"),
			)),
		graph(126, "Sockstat Used", at(0, 46, 12, 10)).
			Targets(targets(
				sockGauge("node_sockstat_sockets_used", "Sockets_used - Sockets currently in use"),
			)),
		graph(220, "Sockstat Memory Size", at(12, 46, 12, 10)).
			Unit("bytes").
			Targets(targets(
				sockGauge("node_sockstat_TCP_mem_bytes", "mem_bytes - TCP sockets in that state"),
				sockGauge("node_sockstat_UDP_mem_bytes", "mem_bytes - UDP sockets in that state"),
			)),
		graph(125, "Sockstat FRAG / RAW", at(0, 56, 12, 10)).
			Targets(targets(
				sockGauge("node_sockstat_FRAG_inuse", "FRAG_inuse - Frag sockets currently in use"),
				sockGauge("node_sockstat_FRAG_memory", "FRAG_memory - Used memory for frag"),
				sockGauge("node_sockstat_RAW_inuse", "RAW_inuse - Raw sockets currently in use"),
			)),
	)
}

// sockGauge is one node_sockstat_* gauge for the selected node, named for
// the gauge: TCP_alloc is tcp_alloc.
func sockGauge(metric, legend string) *prometheusQuery {
	return query(strings.ToLower(strings.TrimPrefix(metric, "node_sockstat_")), metric+`{instance="$node",job="$job"}`).
		IntervalFactor(2).
		LegendFormat(legend)
}
