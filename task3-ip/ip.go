package main

import (
	"fmt"
	"net"
	"os"
	"sort"
	"strings"
)

func main() {
	ifaces, err := net.Interfaces()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error getting interfaces: %v\n", err)
		os.Exit(1)
	}

	// Сортируем интерфейсы по имени, чтобы вывод был детерминированным
	sort.Slice(ifaces, func(i, j int) bool { return ifaces[i].Name < ifaces[j].Name })

	for _, iface := range ifaces {
		fmt.Printf("Interface: %s\n", iface.Name)

		addrs, err := iface.Addrs()
		if err != nil {
			fmt.Printf("  (error fetching addresses: %v)\n", err)
			continue
		}
		if len(addrs) == 0 {
			fmt.Printf("  IP: <none>\n")
			continue
		}

		for _, addr := range addrs {
			// addr.String() часто уже содержит префикс, например "192.168.1.2/24"
			s := addr.String()
			if strings.Contains(s, "/") {
				// Если уже есть "/prefix" — печатаем как есть (сохраняется зона, если есть)
				fmt.Printf("  IP: %s\n", s)
				continue
			}

			// Если префикса нет, пытаемся получить IP и добавить fallback префикс
			switch v := addr.(type) {
			case *net.IPNet:
				ones, _ := v.Mask.Size()
				fmt.Printf("  IP: %s/%d\n", v.IP.String(), ones)
			case *net.IPAddr:
				ip := v.IP
				if ip.To4() != nil {
					fmt.Printf("  IP: %s/32\n", ip.String())
				} else {
					fmt.Printf("  IP: %s/128\n", ip.String())
				}
			default:
				// На всякий случай — просто выводим addr.String()
				fmt.Printf("  IP: %s\n", s)
			}
		}
	}
}
