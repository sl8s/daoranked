package main

import (
	"fmt"
	"golang.org/x/sys/windows/svc"
	"log"
	"os"
	"path/filepath"
	"time"
)

type myService struct {
	logFile *os.File
}

func (m *myService) writeLog(message string) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	logLine := fmt.Sprintf("%s - %s\n", timestamp, message)
	_, _ = m.logFile.WriteString(logLine)
	_ = m.logFile.Sync()
}

func (m *myService) Execute(args []string, request <-chan svc.ChangeRequest, status chan<- svc.Status) (bool, uint32) {
	const cmdsAccepted = svc.AcceptStop | svc.AcceptShutdown | svc.AcceptPauseAndContinue
	status <- svc.Status{State: svc.StartPending}
	status <- svc.Status{State: svc.Running, Accepts: cmdsAccepted}
	m.writeLog("Service started")
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			m.writeLog("5 seconds have passed")
		case changeRequest := <-request:
			switch changeRequest.Cmd {
			case svc.Interrogate:
				status <- changeRequest.CurrentStatus
			case svc.Stop, svc.Shutdown:
				status <- svc.Status{State: svc.StopPending}
				m.writeLog("Service stopped")
				return false, 0
			case svc.Pause:
				status <- svc.Status{State: svc.Paused, Accepts: cmdsAccepted}
				m.writeLog("Service paused")
			case svc.Continue:
				status <- svc.Status{State: svc.Running, Accepts: cmdsAccepted}
				m.writeLog("Service continue")
			default:
				m.writeLog(fmt.Sprintf("%v", changeRequest))
			}
		}
	}
	return false, 1
}

func main() {
	exePath, errorExePath := os.Executable()
	if errorExePath != nil {
		log.Fatal(errorExePath)
		return
	}
	exeDir := filepath.Dir(exePath)
	logFilePath := filepath.Join(exeDir, "debug.log")
	file, errorFile := os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	defer file.Close()
	if errorFile != nil {
		log.Fatal(errorFile)
		return
	}
	errorService := svc.Run("myservice", &myService{logFile: file})
	if errorService != nil {
		log.Fatal(errorService)
		return
	}
}
