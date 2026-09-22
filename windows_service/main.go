package main

import (
	"fmt"
	"golang.org/x/sys/windows/svc"
	"os"
	"path/filepath"
	"time"
)

var postgreSQLURL = ""

type myService struct {
	logFile *os.File
}

func (m *myService) writeLog(message string) {
	m.logFile.WriteString(fmt.Sprintf("%s - %s\n", time.Now().Format("2006-01-02 15:04:05"), message))
	m.logFile.Sync()
}

func (m *myService) Execute(args []string, request <-chan svc.ChangeRequest, status chan<- svc.Status) (bool, uint32) {
	status <- svc.Status{State: svc.StartPending}
	status <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	m.writeLog("Service started")
	m.writeLog(os.Getenv("POSTGRE_SQLURL"))
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	secondsPassed := 1
	for {
		select {
		case <-ticker.C:
			if secondsPassed % 60 == 0 {
				m.writeLog(fmt.Sprintf("1 minutes have passed: %d", secondsPassed))
			}
			if secondsPassed % 120 == 0 {
				m.writeLog(fmt.Sprintf("2 minutes have passed: %d", secondsPassed))
				m.writeLog(fmt.Sprintf("Before dropping: %d", secondsPassed))
				secondsPassed = 0
			}
			secondsPassed++
		case changeRequest := <-request:
			switch changeRequest.Cmd {
			case svc.Interrogate:
				status <- changeRequest.CurrentStatus
			case svc.Stop, svc.Shutdown:
				status <- svc.Status{State: svc.StopPending}
				m.writeLog("Service stopped")
				return false, 0
			}
		}
	}
	return false, 1
}

func main() {
	os.Setenv("POSTGRE_SQLURL", postgreSQLURL)
	exePath, _ := os.Executable()
	healthcheckFile, _ := os.OpenFile(
		filepath.Join(filepath.Dir(exePath), "healthcheck.log"),
		os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	defer healthcheckFile.Close()
	configFile, _ := os.OpenFile(
		filepath.Join(filepath.Dir(exePath), "config.json"),
		os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	defer configFile.Close()
	svc.Run("myservice", &myService{logFile: healthcheckFile})
}
