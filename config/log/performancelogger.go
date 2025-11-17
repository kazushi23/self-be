package log

import (
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

func PerformanceLogger() gin.HandlerFunc {
	// Open the log file in append mode or create it if it doesn't exist
	logFile, err := os.OpenFile("performancefail.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		panic(fmt.Sprintf("Failed to open performance log file: %v", err))
	}

	// Map to track the frequency, cumulative duration, and cumulative response size for router paths
	var routerMetrics = make(map[string]struct {
		frequency         int
		totalDuration     time.Duration
		totalResponseSize int
	})
	var mu sync.Mutex // Mutex to ensure thread-safe updates to the map

	return func(c *gin.Context) {
		startTime := time.Now() // Record the start time of the request

		// Process the request
		c.Next()

		// Calculate the request duration
		duration := time.Since(startTime)

		// Check if the request took more than 50ms
		if duration > 50*time.Millisecond {
			routerPath := fmt.Sprintf("%s|%s", c.Request.Method, c.Request.URL.Path)

			mu.Lock()
			// Update the metrics for the current route
			metrics := routerMetrics[routerPath]
			metrics.frequency++                          // Increment the frequency
			metrics.totalDuration += duration            // Add the current request's duration to the total
			metrics.totalResponseSize += c.Writer.Size() // Add the current response size to the total
			routerMetrics[routerPath] = metrics
			mu.Unlock()

			// Calculate averages
			avgDuration := float64(metrics.totalDuration) / float64(metrics.frequency)
			avgResponseSize := float64(metrics.totalResponseSize) / float64(metrics.frequency)

			// Gather additional log details
			requestSize := c.Request.ContentLength
			responseSize := c.Writer.Size()
			clientIP := c.ClientIP()

			// Construct the log entry with the frequency, avg duration, and avg response size in a compact format
			logEntry := fmt.Sprintf(
				"[GIN] %s | %d | %v | %s | %s \"%s\" | ReqSize: %d | RespSize: %d | Freq: %d | AvgDur: %.4fms | AvgRespSize: %.2f bytes\n",
				time.Now().Format("2006/01/02 - 15:04:05"),
				c.Writer.Status(),
				duration,
				clientIP,
				c.Request.Method,
				c.Request.URL.Path,
				requestSize,
				responseSize,
				metrics.frequency, // Updated frequency
				avgDuration / float64(time.Millisecond),  // Average duration in milliseconds
				avgResponseSize,  // Average response size
			)

			// Write the log entry to the file
			if _, err := logFile.WriteString(logEntry); err != nil {
				fmt.Printf("Failed to write to performance log file: %v\n", err)
			}
		}
	}
}
