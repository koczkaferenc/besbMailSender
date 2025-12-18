package log

import (
  "os"
  "fmt"
  "time"
)

var logfilename string
var loglevel int
var currenttime string

/*****************************************************
* Jobok feldolgozása
*****************************************************/
func Init(filename string, level int) {
  logfilename = filename
  loglevel = level
}

// Log üzenet kiírása a logfájlba
func Logmessage(message string, level int) {
  // Csak akkor írjuk a logot, ha szükséges
  if level > loglevel {
    return
  }
  f, err := os.OpenFile(logfilename, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0644)
  if err != nil {
    fmt.Println("Hiba a logfile megnyitása során: ", err)
    return
  }
  currenttime = time.Now().Format("2006-01-02 15:04:05")
  line := fmt.Sprintf("[%s][%d]: %s\n", currenttime, level, message)
  _, err = f.WriteString(line)
  if err != nil {
    fmt.Println("Hiba a logfile-ba írás során: ", err)
  }
  f.Close()
}