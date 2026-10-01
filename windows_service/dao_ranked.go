package main

import (
	"fmt"
	"golang.org/x/sys/windows/svc"
	"os"
	"time"
	"windows_service/services"
)

type dAORanked struct {
	logFile       *os.File
	minutesPassed int
}

const minutesForUpdate = 2

func (dAOR *dAORanked) writeLog(message string) {
	dAOR.logFile.WriteString(fmt.Sprintf("%s - %s\n", time.Now().Format("2006-01-02 15:04:05"), message))
	dAOR.logFile.Sync()
}

func (dAOR *dAORanked) Execute(args []string, requestChan <-chan svc.ChangeRequest, statusChan chan<- svc.Status) (bool, uint32) {
	statusChan <- svc.Status{State: svc.StartPending}
	statusChan <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	errorInitDB := services.InitToPostgreSQLDatabaseService()
	if errorInitDB != nil {
		// Write to .log
		return false, 1
	}
	ticker := time.NewTicker(minutesForUpdate * time.Minute)
	defer dispose(ticker)
	dAOR.writeLog("Service started")
	for {
		if dAOR.isRecursionCompletedForFuncExecute(ticker.C, requestChan, statusChan) {
			break
		}
	}
	dAOR.writeLog("Service stopped")
	return false, 1
}

func (dAOR *dAORanked) isRecursionCompletedForFuncExecute(tickerChan <-chan time.Time, requestChan <-chan svc.ChangeRequest, statusChan chan<- svc.Status) bool {
	select {
	case <-tickerChan:
		switch dAOR.minutesPassed {
		case 0:
			dAOR.minutesPassed = dAOR.minutesPassed + minutesForUpdate
			// Read Characters q.xml DAO
			// Write .log
			dAOR.writeLog(fmt.Sprintf("%d minutes have passed.", dAOR.minutesPassed))
			return false
		case 2:
			dAOR.minutesPassed = dAOR.minutesPassed + minutesForUpdate
			// Read Characters q.xml DAO
			// Read Settings AddIns.xml DAO
			// Write .log
			dAOR.writeLog(fmt.Sprintf("%d minutes have passed. Maximum 4 minutes", dAOR.minutesPassed))
			dAOR.minutesPassed = 0
			return false
		default:
			// Write .log
			dAOR.writeLog(fmt.Sprintf("Bug: %d", dAOR.minutesPassed))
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
			return true
		default:
			// Write .log
			dAOR.writeLog(fmt.Sprintf("Bug: %#v", newRequestChan))
			return false
		}
	}
	return false
}

func dispose(ticker *time.Ticker) {
	ticker.Stop()
	services.CloseToReqRESTAPIService()
	errorCloseDB := services.CloseToPostgreSQLDatabaseService()
	if errorCloseDB != nil {
		// Write to .log
		return
	}
}
