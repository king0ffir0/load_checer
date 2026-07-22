package main

import (
	"fmt"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
)

func main() {
	//initChech()
	disk_inf()
	/*for {
		//cpu_persent()
		//memory_persent()
	}*/
}

func initChech() {
	cpuInfo, _ := cpu.Info()
	fmt.Println("cpu info:", cpuInfo)
}

func cpu_persent() {
	cpu_pers, _ := cpu.Percent(time.Second, false)
	fmt.Println("cpu %:", cpu_pers)
	//return cpu_pers()
}

func memory_persent() {
	memory, _ := mem.VirtualMemory()
	fmt.Println("memory info:", memory.UsedPercent)

}

func disk_inf() {
	disk_names, _ := disk.Partitions(false)
	for _, part := range disk_names {
		diskUsPers, _ := disk.Usage(part.Mountpoint)
		fmt.Printf("%s %1f\n", part.Mountpoint, diskUsPers.UsedPercent)
	}

}
