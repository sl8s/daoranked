package main

import (
	"fmt"
	"golang.org/x/sys/windows/svc"
	"os"
	"time"
)

type dAORanked struct {
	logFile       *os.File
	minutesPassed int
}

func (dAOR *dAORanked) writeLog(message string) {
	dAOR.logFile.WriteString(fmt.Sprintf("%s - %s\n", time.Now().Format("2006-01-02 15:04:05"), message))
	dAOR.logFile.Sync()
}

func (dAOR *dAORanked) Execute(args []string, requestChan <-chan svc.ChangeRequest, statusChan chan<- svc.Status) (bool, uint32) {
	statusChan <- svc.Status{State: svc.StartPending}
	statusChan <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()
	dAOR.writeLog("Service started")
	for {
		if dAOR.isRecursionCompletedForFuncExecute(ticker.C, requestChan, statusChan) {
			break
		}
	}
	return false, 1
}

func (dAOR *dAORanked) isRecursionCompletedForFuncExecute(tickerChan <-chan time.Time, requestChan <-chan svc.ChangeRequest, statusChan chan<- svc.Status) bool {
	select {
	case <-tickerChan:
		switch dAOR.minutesPassed {
		case 0:
			// One asynchorinized task
			dAOR.minutesPassed++
			dAOR.writeLog(fmt.Sprintf("%d minutes have passed", dAOR.minutesPassed))
			return false
		case 1:
			dAOR.minutesPassed++
			// Two asynchorinized tasks
			dAOR.writeLog(fmt.Sprintf("%d minutes have passed", dAOR.minutesPassed))
			dAOR.writeLog(fmt.Sprintf("Before dropping: %d", dAOR.minutesPassed))
			dAOR.minutesPassed = 0
			return false
		default:
			dAOR.writeLog(fmt.Sprintf("Default: %d", dAOR.minutesPassed))
			dAOR.minutesPassed = 0
			return false
		}
	case newRequestChan := <-requestChan:
		switch newRequestChan.Cmd {
		case svc.Interrogate:
			statusChan <- newRequestChan.CurrentStatus
			return false
		case svc.Stop, svc.Shutdown:
			statusChan <- svc.Status{State: svc.StopPending}
			// One asynchorinized task
			dAOR.writeLog("Service stopped")
			return true
		default:
			// One asynchorinized task
			dAOR.writeLog(fmt.Sprintf("Default: %#v", newRequestChan))
			return false
		}
	}
	return false
}
