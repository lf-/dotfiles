package dashboards

import (
	"strings"

	"github.com/grafana/grafana-foundation-sdk/go/dashboard"
	"github.com/grafana/grafana-foundation-sdk/go/timeseries"
)

func memoryMeminfo() section {
	return collapsed(row(336, "Memory Meminfo", 5),
		memGraph(136, "Memory Active / Inactive", at(0, 6, 12, 10),
			memField("Inactive", `Inactive - Memory which has been less recently used.  It is more eligible to be reclaimed for other purposes`),
			memField("Active", `Active - Memory that has been used more recently and usually not reclaimed unless absolutely necessary`),
		),
		memGraph(135, "Memory Commited", at(12, 6, 12, 10),
			memField("Committed_AS", `Committed_AS - Amount of memory presently allocated on the system`),
			memField("CommitLimit", `CommitLimit - Amount of  memory currently available to be allocated on the system`),
		),
		memGraph(191, "Memory Active / Inactive Detail", at(0, 16, 12, 10),
			memField("Inactive_file", `Inactive_file - File-backed memory on inactive LRU list`),
			memField("Inactive_anon", `Inactive_anon - Anonymous and swap cache on inactive LRU list, including tmpfs (shmem)`),
			memField("Active_file", `Active_file - File-backed memory on active LRU list`),
			memField("Active_anon", `Active_anon - Anonymous and swap cache on active least-recently-used (LRU) list, including tmpfs`),
		),
		memGraph(130, "Memory Writeback and Dirty", at(12, 16, 12, 10),
			memField("Writeback", `Writeback - Memory which is actively being written back to disk`),
			memField("WritebackTmp", `WritebackTmp - Memory used by FUSE for temporary writeback buffers`),
			memField("Dirty", `Dirty - Memory which is waiting to get written back to the disk`),
		),
		memGraph(138, "Memory Shared and Mapped", at(0, 26, 12, 10),
			memField("Mapped", `Mapped - Used memory in mapped pages files which have been mmaped, such as libraries`),
			memField("Shmem", `Shmem - Used shared memory (shared between several processes, thus including RAM disks)`),
			memField("ShmemHugePages", `ShmemHugePages - Memory used by shared memory (shmem) and tmpfs allocated  with huge pages`),
			memField("ShmemPmdMapped", `ShmemPmdMapped - Ammount of shared (shmem/tmpfs) memory backed by huge pages`),
		),
		memGraph(131, "Memory Slab", at(12, 26, 12, 10),
			memField("SUnreclaim", `SUnreclaim - Part of Slab, that cannot be reclaimed on memory pressure`),
			memField("SReclaimable", `SReclaimable - Part of Slab, that might be reclaimed, such as caches`),
		),
		memGraph(70, "Memory Vmalloc", at(0, 36, 12, 10),
			memField("VmallocChunk", `VmallocChunk - Largest contigious block of vmalloc area which is free`),
			memField("VmallocTotal", `VmallocTotal - Total size of vmalloc memory area`),
			memField("VmallocUsed", `VmallocUsed - Amount of vmalloc area which is used`),
		),
		memGraph(333, "Memory Stack", at(12, 36, 12, 12),
			memQuery("apps", `node_memory_MemTotal_bytes{instance="$node",job="$job"} - node_memory_MemFree_bytes{instance="$node",job="$job"} - node_memory_Buffers_bytes{instance="$node",job="$job"} - node_memory_Cached_bytes{instance="$node",job="$job"} - node_memory_Slab_bytes{instance="$node",job="$job"} - node_memory_PageTables_bytes{instance="$node",job="$job"} - node_memory_SwapCached_bytes{instance="$node",job="$job"}`, `Apps - Memory used by user-space applications`),
			memField("PageTables", `PageTables - Memory used to map between virtual and physical memory addresses`),
			memField("SwapCached", `SwapCache - Memory that keeps track of pages that have been fetched from swap but not yet been modified`),
			memField("Slab", `Slab - Memory used by the kernel to cache data structures for its own use (caches like inode, dentry, etc)`),
			memField("Cached", `Cache - Parked file data (file content) cache`),
			memField("Buffers", `Buffers - Block device (e.g. harddisk) cache`),
			memField("MemFree", `Unused - Free memory unassigned`),
			memQuery("swap", `(node_memory_SwapTotal_bytes{instance="$node",job="$job"} - node_memory_SwapFree_bytes{instance="$node",job="$job"})`, `Swap - Swap space used`),
			memField("HardwareCorrupted", `Hardware Corrupted - Amount of RAM that the kernel identified as corrupted / not working`),
		),
		memGraph(129, "Memory Anonymous", at(0, 46, 12, 10),
			memField("AnonHugePages", `AnonHugePages - Memory in anonymous huge pages`),
			memField("AnonPages", `AnonPages - Memory in user pages not backed by files`),
		),
		memGraph(159, "Memory Bounce", at(12, 48, 12, 10),
			memField("Bounce", `Bounce - Memory used for block device bounce buffers`),
		),
		memGraph(140, "Memory HugePages Counter", at(0, 56, 12, 10),
			memQuery("hugepages_free", `node_memory_HugePages_Free{instance="$node",job="$job"}`, `HugePages_Free - Huge pages in the pool that are not yet allocated`),
			memQuery("hugepages_rsvd", `node_memory_HugePages_Rsvd{instance="$node",job="$job"}`, `HugePages_Rsvd - Huge pages for which a commitment to allocate from the pool has been made, but no allocation has yet been made`),
			memQuery("hugepages_surp", `node_memory_HugePages_Surp{instance="$node",job="$job"}`, `HugePages_Surp - Huge pages in the pool above the value in /proc/sys/vm/nr_hugepages`),
		),
		memGraph(160, "Memory Kernel / CPU", at(12, 58, 12, 10),
			memField("KernelStack", `KernelStack - Kernel memory stack. This is not reclaimable`),
			memField("Percpu", `PerCPU - Per CPU memory allocated dynamically by loadable modules`),
		),
		memGraph(128, "Memory DirectMap", at(0, 66, 12, 10),
			memField("DirectMap1G", `DirectMap1G - Amount of pages mapped as this size`),
			memField("DirectMap2M", `DirectMap2M - Amount of pages mapped as this size`),
			memField("DirectMap4k", `DirectMap4K - Amount of pages mapped as this size`),
		),
		memGraph(71, "Memory HugePages Size", at(12, 68, 12, 10),
			memQuery("hugepages_total", `node_memory_HugePages_Total{instance="$node",job="$job"}`, `HugePages - Total size of the pool of huge pages`),
			memField("Hugepagesize", `Hugepagesize - Huge Page size`),
		),
		memGraph(132, "Memory NFS", at(0, 76, 12, 10),
			memField("NFS_Unstable", `NFS Unstable - Memory in NFS pages sent to the server, but not yet commited to the storage`),
		),
		memGraph(137, "Memory Unevictable and MLocked", at(12, 78, 12, 10),
			memField("Unevictable", `Unevictable - Amount of unevictable memory that can't be swapped out for a variety of reasons`),
			memField("Mlocked", `MLocked - Size of pages locked to memory using the mlock() system call`),
		),
	)
}

// memGraph is a bytes graph of /proc/meminfo series.
func memGraph(id uint32, title string, pos dashboard.GridPos, qs ...*prometheusQuery) *timeseries.PanelBuilder {
	return graph(id, title, pos).Unit("bytes").Targets(targets(qs...))
}

// memField is one /proc/meminfo field, legended with its name and what it
// means, and named for the field.
func memField(field, legend string) *prometheusQuery {
	return memQuery(strings.ToLower(field), `node_memory_`+field+`_bytes{instance="$node",job="$job"}`, legend)
}

// memQuery is a meminfo series that isn't just one field's.
func memQuery(refID, expr, legend string) *prometheusQuery {
	return query(refID, expr).IntervalFactor(2).LegendFormat(legend)
}
