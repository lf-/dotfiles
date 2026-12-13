package dashboards

import "strings"

func networkNetstat() section {
	return collapsed(row(343, "Network Netstat", 36),
		graph(221, "Netstat IP In / Out Octets", at(0, 37, 12, 10)).
			Unit("short").
			Targets(targets(
				netstatRate("IpExt_InOctets", "InOctets - Received octets"),
				netstatRate("IpExt_OutOctets", "OutOctets - Sent octets"),
			)),
		graph(50, "ICMP Errors", at(12, 37, 12, 10)).
			Targets(targets(
				netstatRate("Icmp_InErrors", "InErrors - Messages which the entity received but determined as having ICMP-specific errors (bad ICMP checksums, bad length, etc.)"),
			)),
		graph(115, "ICMP In / Out", at(0, 47, 12, 10)).
			Targets(targets(
				netstatRate("Icmp_InMsgs", "InMsgs -  Messages which the entity received. Note that this counter includes all those counted by icmpInErrors"),
				netstatRate("Icmp_OutMsgs", "OutMsgs - Messages which this entity attempted to send. Note that this counter includes all those counted by icmpOutErrors"),
			)),
		graph(109, "UDP Errors", at(12, 47, 12, 10)).
			Targets(targets(
				netstatRate("Udp_InErrors", "InErrors - UDP Datagrams that could not be delivered to an application"),
				netstatRate("Udp_NoPorts", "NoPorts - UDP Datagrams received on a port with no listener"),
				netstatRate("UdpLite_InErrors", "InErrors Lite - UDPLite Datagrams that could not be delivered to an application").IntervalFactor(1),
				netstatRate("Udp_RcvbufErrors", "RcvbufErrors - UDP buffer errors received"),
				netstatRate("Udp_SndbufErrors", "SndbufErrors - UDP buffer errors send"),
			)),
		graph(55, "UDP In / Out", at(0, 57, 12, 10)).
			Targets(targets(
				netstatRate("Udp_InDatagrams", "InDatagrams - Datagrams received"),
				netstatRate("Udp_OutDatagrams", "OutDatagrams - Datagrams sent"),
			)),
		graph(104, "TCP Errors", at(12, 57, 12, 10)).
			Targets(targets(
				netstatRate("TcpExt_ListenOverflows", "ListenOverflows - Times the listen queue of a socket overflowed"),
				netstatRate("TcpExt_ListenDrops", "ListenDrops - SYNs to LISTEN sockets ignored"),
				netstatRate("TcpExt_TCPSynRetrans", "TCPSynRetrans - SYN-SYN/ACK retransmits to break down retransmissions in SYN, fast/timeout retransmits"),
				netstatRate("Tcp_RetransSegs", "RetransSegs - Segments retransmitted - that is, the number of TCP segments transmitted containing one or more previously transmitted octets").IntervalFactor(1),
				netstatRate("Tcp_InErrs", "InErrs - Segments received in error (e.g., bad TCP checksums)").IntervalFactor(1),
			)),
		graph(299, "TCP In / Out", at(0, 67, 12, 10)).
			Targets(targets(
				netstatRate("Tcp_InSegs", "InSegs - Segments received, including those received in error. This count includes segments received on currently established connections"),
				netstatRate("Tcp_OutSegs", "OutSegs - Segments sent, including those on current connections but excluding those containing only retransmitted octets"),
			)),
		graph(91, "TCP SynCookie", at(12, 67, 12, 10)).
			Targets(targets(
				netstatRate("TcpExt_SyncookiesFailed", "SyncookiesFailed - Invalid SYN cookies received"),
				netstatRate("TcpExt_SyncookiesRecv", "SyncookiesRecv - SYN cookies received"),
				netstatRate("TcpExt_SyncookiesSent", "SyncookiesSent - SYN cookies sent"),
			)),
		graph(85, "TCP Connections", at(0, 77, 12, 10)).
			Targets(targets(
				query("established", `node_netstat_Tcp_CurrEstab{instance="$node",job="$job"}`).
					IntervalFactor(2).
					LegendFormat("CurrEstab - TCP connections for which the current state is either ESTABLISHED or CLOSE- WAIT"),
				query("max_connections", `node_netstat_Tcp_MaxConn{instance="$node",job="$job"}`).
					IntervalFactor(2).
					LegendFormat(`MaxConn - Limit on the total number of TCP connections the entity can support (Dinamic is "-1")`),
			)),
		graph(82, "TCP Direct Transition", at(12, 77, 12, 10)).
			Targets(targets(
				netstatRate("Tcp_ActiveOpens", "ActiveOpens - TCP connections that have made a direct transition to the SYN-SENT state from the CLOSED state"),
				netstatRate("Tcp_PassiveOpens", "PassiveOpens - TCP connections that have made a direct transition to the SYN-RCVD state from the LISTEN state"),
			)),
	)
}

// netstatRate is the per-second rate of one node_netstat_* counter for the
// selected node, named for the counter: Tcp_ActiveOpens is tcp_activeopens.
func netstatRate(counter, legend string) *prometheusQuery {
	return query(strings.ToLower(counter), `rate(node_netstat_`+counter+`{instance="$node",job="$job"}[$__rate_interval])`).
		IntervalFactor(2).
		LegendFormat(legend)
}
