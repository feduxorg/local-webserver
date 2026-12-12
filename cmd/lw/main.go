package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"strconv"
	"strings"

	"github.com/feduxorg/local-webserver/internal/cli"
	"github.com/skratchdot/open-golang/open"
)

func main() {
	go func() {
		sigchan := make(chan os.Signal, 1)
		signal.Notify(sigchan, os.Interrupt)
		<-sigchan
		fmt.Print("Captured CTRL-C. Exit..\n")

		os.Exit(0)
	}()

	conf := cli.Config{}
	conf.ParseArgs()

	if conf.NetworkInterface == "" {
		conf.NetworkInterface = cli.DeterminInterfaceToListenOn()
		fmt.Println("")
	}

	host := strings.Trim(conf.NetworkInterface, "[]")
	bind := net.JoinHostPort(host, strconv.Itoa(conf.Port))

	files, err := cli.NewSafeFileSystem(conf.WorkingDirectory)
	if err != nil {
		log.Fatal(err)
	}

	// Listen before opening the browser: if the port is taken, the browser must
	// not show whatever else is running there.
	listener, err := net.Listen("tcp", bind)
	if err != nil {
		log.Fatal(err)
	}

	if conf.OpenBrowser {
		openBrowser(fmt.Sprintf("http://%s/index.html", bind), conf.Silent)
	}

	var accessLog io.Writer

	if !conf.Silent {
		fmt.Printf("Server listens on %s\n", bind)
		fmt.Printf("\nRequests:\n")
		accessLog = os.Stdout
	}

	listenIP := listener.Addr().(*net.TCPAddr).IP
	handler := cli.NewHandler(files, host, listenIP, accessLog)

	log.Fatal(cli.NewServer(handler).Serve(listener))
}

func openBrowser(url string, silent bool) {
	if !silent {
		fmt.Printf("Open browser with %s\n", url)
	}

	err := open.Start(url)

	if err != nil {
		log.Fatal(err)
	}
}
