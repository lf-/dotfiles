package dashboards

import (
	"github.com/grafana/grafana-foundation-sdk/go/dashboard"
	"github.com/grafana/grafana-foundation-sdk/go/timeseries"
)

func memoryMeminfo() section {
	return collapsed(row(336, "Memory Meminfo", 5),
		memGraph(136, "Memory Active / Inactive", at(0, 6, 12, 10),
			memQuery(`node_memory_Inactive_bytes{instance="$node",job="$job"}`, `Inactive - Memory which has been less recently used.  It is more eligible to be reclaimed for other purposes`),
			memQuery(`node_memory_Active_bytes{instance="$node",job="$job"}`, `Active - Memory that has been used more recently and usually not reclaimed unless absolutely necessary`),
		),
		memGraph(135, "Memory Commited", at(12, 6, 12, 10),
			memQuery(`node_memory_Committed_AS_bytes{instance="$node",job="$job"}`, `Committed_AS - Amount of memory presently allocated on the system`),
			memQuery(`node_memory_CommitLimit_bytes{instance="$node",job="$job"}`, `CommitLimit - Amount of  memory currently available to be allocated on the system`),
		),
		memGraph(191, "Memory Active / Inactive Detail", at(0, 16, 12, 10),
			memQuery(`node_memory_Inactive_file_bytes{instance="$node",job="$job"}`, `Inactive_file - File-backed memory on inactive LRU list`),
			memQuery(`node_memory_Inactive_anon_bytes{instance="$node",job="$job"}`, `Inactive_anon - Anonymous and swap cache on inactive LRU list, including tmpfs (shmem)`),
			memQuery(`node_memory_Active_file_bytes{instance="$node",job="$job"}`, `Active_file - File-backed memory on active LRU list`),
			memQuery(`node_memory_Active_anon_bytes{instance="$node",job="$job"}`, `Active_anon - Anonymous and swap cache on active least-recently-used (LRU) list, including tmpfs`),
		),
		memGraph(130, "Memory Writeback and Dirty", at(12, 16, 12, 10),
			memQuery(`node_memory_Writeback_bytes{instance="$node",job="$job"}`, `Writeback - Memory which is actively being written back to disk`),
			memQuery(`node_memory_WritebackTmp_bytes{instance="$node",job="$job"}`, `WritebackTmp - Memory used by FUSE for temporary writeback buffers`),
			memQuery(`node_memory_Dirty_bytes{instance="$node",job="$job"}`, `Dirty - Memory which is waiting to get written back to the disk`),
		),
		memGraph(138, "Memory Shared and Mapped", at(0, 26, 12, 10),
			memQuery(`node_memory_Mapped_bytes{instance="$node",job="$job"}`, `Mapped - Used memory in mapped pages files which have been mmaped, such as libraries`),
			memQuery(`node_memory_Shmem_bytes{instance="$node",job="$job"}`, `Shmem - Used shared memory (shared between several processes, thus including RAM disks)`),
			memQuery(`node_memory_ShmemHugePages_bytes{instance="$node",job="$job"}`, `ShmemHugePages - Memory used by shared memory (shmem) and tmpfs allocated  with huge pages`),
			memQuery(`node_memory_ShmemPmdMapped_bytes{instance="$node",job="$job"}`, `ShmemPmdMapped - Ammount of shared (shmem/tmpfs) memory backed by huge pages`),
		),
		memGraph(131, "Memory Slab", at(12, 26, 12, 10),
			memQuery(`node_memory_SUnreclaim_bytes{instance="$node",job="$job"}`, `SUnreclaim - Part of Slab, that cannot be reclaimed on memory pressure`),
			memQuery(`node_memory_SReclaimable_bytes{instance="$node",job="$job"}`, `SReclaimable - Part of Slab, that might be reclaimed, such as caches`),
		),
		memGraph(70, "Memory Vmalloc", at(0, 36, 12, 10),
			memQuery(`node_memory_VmallocChunk_bytes{instance="$node",job="$job"}`, `VmallocChunk - Largest contigious block of vmalloc area which is free`),
			memQuery(`node_memory_VmallocTotal_bytes{instance="$node",job="$job"}`, `VmallocTotal - Total size of vmalloc memory area`),
			memQuery(`node_memory_VmallocUsed_bytes{instance="$node",job="$job"}`, `VmallocUsed - Amount of vmalloc area which is used`),
		),
		memGraph(333, "Memory Stack", at(12, 36, 12, 12),
			memQuery(`node_memory_MemTotal_bytes{instance="$node",job="$job"} - node_memory_MemFree_bytes{instance="$node",job="$job"} - node_memory_Buffers_bytes{instance="$node",job="$job"} - node_memory_Cached_bytes{instance="$node",job="$job"} - node_memory_Slab_bytes{instance="$node",job="$job"} - node_memory_PageTables_bytes{instance="$node",job="$job"} - node_memory_SwapCached_bytes{instance="$node",job="$job"}`, `Apps - Memory used by user-space applications`),
			memQuery(`node_memory_PageTables_bytes{instance="$node",job="$job"}`, `PageTables - Memory used to map between virtual and physical memory addresses`),
			memQuery(`node_memory_SwapCached_bytes{instance="$node",job="$job"}`, `SwapCache - Memory that keeps track of pages that have been fetched from swap but not yet been modified`),
			memQuery(`node_memory_Slab_bytes{instance="$node",job="$job"}`, `Slab - Memory used by the kernel to cache data structures for its own use (caches like inode, dentry, etc)`),
			memQuery(`node_memory_Cached_bytes{instance="$node",job="$job"}`, `Cache - Parked file data (file content) cache`),
			memQuery(`node_memory_Buffers_bytes{instance="$node",job="$job"}`, `Buffers - Block device (e.g. harddisk) cache`),
			memQuery(`node_memory_MemFree_bytes{instance="$node",job="$job"}`, `Unused - Free memory unassigned`),
			memQuery(`(node_memory_SwapTotal_bytes{instance="$node",job="$job"} - node_memory_SwapFree_bytes{instance="$node",job="$job"})`, `Swap - Swap space used`),
			memQuery(`node_memory_HardwareCorrupted_bytes{instance="$node",job="$job"}`, `Hardware Corrupted - Amount of RAM that the kernel identified as corrupted / not working`),
		),
		memGraph(129, "Memory Anonymous", at(0, 46, 12, 10),
			memQuery(`node_memory_AnonHugePages_bytes{instance="$node",job="$job"}`, `AnonHugePages - Memory in anonymous huge pages`),
			memQuery(`node_memory_AnonPages_bytes{instance="$node",job="$job"}`, `AnonPages - Memory in user pages not backed by files`),
		),
		memGraph(159, "Memory Bounce", at(12, 48, 12, 10),
			memQuery(`node_memory_Bounce_bytes{instance="$node",job="$job"}`, `Bounce - Memory used for block device bounce buffers`),
		),
		memGraph(140, "Memory HugePages Counter", at(0, 56, 12, 10),
			memQuery(`node_memory_HugePages_Free{instance="$node",job="$job"}`, `HugePages_Free - Huge pages in the pool that are not yet allocated`),
			memQuery(`node_memory_HugePages_Rsvd{instance="$node",job="$job"}`, `HugePages_Rsvd - Huge pages for which a commitment to allocate from the pool has been made, but no allocation has yet been made`),
			memQuery(`node_memory_HugePages_Surp{instance="$node",job="$job"}`, `HugePages_Surp - Huge pages in the pool above the value in /proc/sys/vm/nr_hugepages`),
		),
		memGraph(160, "Memory Kernel / CPU", at(12, 58, 12, 10),
			memQuery(`node_memory_KernelStack_bytes{instance="$node",job="$job"}`, `KernelStack - Kernel memory stack. This is not reclaimable`),
			memQuery(`node_memory_Percpu_bytes{instance="$node",job="$job"}`, `PerCPU - Per CPU memory allocated dynamically by loadable modules`),
		),
		memGraph(128, "Memory DirectMap", at(0, 66, 12, 10),
			memQuery(`node_memory_DirectMap1G_bytes{instance="$node",job="$job"}`, `DirectMap1G - Amount of pages mapped as this size`),
			memQuery(`node_memory_DirectMap2M_bytes{instance="$node",job="$job"}`, `DirectMap2M - Amount of pages mapped as this size`),
			memQuery(`node_memory_DirectMap4k_bytes{instance="$node",job="$job"}`, `DirectMap4K - Amount of pages mapped as this size`),
		),
		memGraph(71, "Memory HugePages Size", at(12, 68, 12, 10),
			memQuery(`node_memory_HugePages_Total{instance="$node",job="$job"}`, `HugePages - Total size of the pool of huge pages`),
			memQuery(`node_memory_Hugepagesize_bytes{instance="$node",job="$job"}`, `Hugepagesize - Huge Page size`),
		),
		memGraph(132, "Memory NFS", at(0, 76, 12, 10),
			memQuery(`node_memory_NFS_Unstable_bytes{instance="$node",job="$job"}`, `NFS Unstable - Memory in NFS pages sent to the server, but not yet commited to the storage`),
		),
		memGraph(137, "Memory Unevictable and MLocked", at(12, 78, 12, 10),
			memQuery(`node_memory_Unevictable_bytes{instance="$node",job="$job"}`, `Unevictable - Amount of unevictable memory that can't be swapped out for a variety of reasons`),
			memQuery(`node_memory_Mlocked_bytes{instance="$node",job="$job"}`, `MLocked - Size of pages locked to memory using the mlock() system call`),
		),
	)
}

// memGraph is a bytes graph of /proc/meminfo series.
func memGraph(id uint32, title string, pos dashboard.GridPos, qs ...*prometheusQuery) *timeseries.PanelBuilder {
	return graph(id, title, pos).Unit("bytes").Targets(targets(qs...))
}

// memQuery is one meminfo series, legended with the field name and what it
// means.
func memQuery(expr, legend string) *prometheusQuery {
	return query(expr).IntervalFactor(2).LegendFormat(legend)
}
