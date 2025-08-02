package main

import (
    "encoding/csv"
    "fmt"
    "os"
    "time"

    "github.com/showwin/speedtest-go/speedtest"
)

func main() {
    serverList, err := speedtest.FetchServers()
    if err != nil {
        fmt.Sprintf("Error Fetching Servers: ", err);
    }
    fmt.Sprintf("Current Server list: ", serverList);

    workingServerList, err := speedtest.FetchServers()
    if err != nil {
        fmt.Println("Error Fetching Servers:", err)
        return
    }

    if len(workingServerList) == 0 {
        fmt.Println("No servers found.")
        return
    }

    targetServer := serverList[0]

    err = targetServer.PingTest(func(latency time.Duration) {
        fmt.Printf("Ping latency: %v\n", latency)
    })
    if err != nil {
        fmt.Println("Ping test error:", err)
    }

    targetServer.DownloadTest()
    targetServer.UploadTest()

    // Prepare result
    timestamp := time.Now().Format(time.RFC3339)
    result := []string{
        timestamp,
        fmt.Sprintf("%.2f", targetServer.Latency.Seconds()*1000), // ms
        fmt.Sprintf("%.2f", (float64(targetServer.DLSpeed) * 8) / (1024 * 1024)),      // Mbps
        fmt.Sprintf("%.2f", (float64(targetServer.ULSpeed) * 8) / (1024 * 1024)),      // Mbps
    }

    // Open or create CSV
    file, err := os.OpenFile("speed_results.csv", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
    if err != nil {
        panic(err)
    }
    defer file.Close()

    writer := csv.NewWriter(file)
    defer writer.Flush()

    // Write header if file is new
    fi, _ := file.Stat()
    if fi.Size() == 0 {
        writer.Write([]string{"Time", "Ping(ms)", "Download(Mbps)", "Upload(Mbps)"})
    }

    writer.Write(result)

    fmt.Println("Speed test logged at", timestamp, result)
}

