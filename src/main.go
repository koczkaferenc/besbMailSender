package main

import (
  "fmt"
  "os"
  "besbmailserver/log"
  "besbmailserver/config"
  "besbmailserver/dbservices"
  "besbmailserver/mail"
  "besbmailserver/types"
)

var (
  err error
  configFile string = "config.yaml"
  cfg *types.Config
)

/*****************************************************
* Konfig yaml betöltése
*****************************************************/
func loadConfig() {
  cfg, err = config.LoadConfig(configFile)
  if err != nil {
    fmt.Println("A konfigurációs fájl nem olvasható :", err)
    os.Exit(1)
  }
}

/*****************************************************
* Modulok inicializálása
*****************************************************/
func initModules() {
  // Log Init
  log.Init(cfg.Log.Logfile, cfg.Log.Loglevel)

  // Db Init
  dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true", cfg.Db.User, cfg.Db.Pass, cfg.Db.Server, cfg.Db.Port, cfg.Db.Db)
  err = dbservices.Init(dsn)
  if err != nil {
    log.Logmessage(fmt.Sprintf("Adatbázis kapcsolati hiba a main() függvényben: %v", err), 1)
    os.Exit(1)
  }
  // Mail Init
  mail.Init(cfg)
}

/*****************************************************
* Jobok feldolgozása
*****************************************************/
func processJobs() {
    jobs, err := dbservices.GetJobs()
  if err != nil {
    log.Logmessage(fmt.Sprintf("A Getjobs() függvény hibát adott vissza: %v", err), 1)
  }

  for _, job := range jobs {

    // Ha nem létezik a küldendő fájl:
    fullPath := cfg.Files.Rootdir + "/" + job.Filename
    if _, err := os.Stat(fullPath); os.IsNotExist(err) {
    	log.Logmessage(fmt.Sprintf("A küldendő fájl nem található: %s", fullPath), 1)
      // TODO: adatbázisba logolni
    	continue // kihagyjuk ezt a job-ot
    }

    // Ha még nem értük el a próbálkozások maximális számát
    if job.Probak < cfg.Mail.Maxtries {
      err = mail.Processmail(job.Filename, job.Cimek)
      if err != nil {
        log.Logmessage(fmt.Sprintf("Hiba a levél kézbesítése során: %+v", job), 1)
      } else {
        log.Logmessage(fmt.Sprintf("Levél sikeresen kézbesítve: %+v", job), 1)
      }

      // fmt.Printf("ID: %d, Fájl: %s, Címek: %s, Statusz: %d, Probák: %d\n", job.ID, job.Filename, job.Cimek, job.Statusz, job.Probak)
    }
  }
}

func main() {
  log.Logmessage("Szerver indul.", 1)
  loadConfig()
  log.Logmessage(fmt.Sprintf("Konfigurációs beállítások: %+v", cfg), 3)  
  initModules()
  processJobs()
}