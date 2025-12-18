package main

import (
  "fmt"
  "os"
  "besbmailserver/config"
  "besbmailserver/dbservices"
)

var err error

func main() {
  configFile := "config.yaml"
  cfg, err := config.LoadConfig(configFile)
  if err != nil {
    fmt.Println("A konfigurációs fájl nem olvasható :", err)
    os.Exit(1)
  }
  fmt.Printf("%+v\n", cfg)

  // Db Init
  dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true", cfg.Db.User, cfg.Db.Pass, cfg.Db.Server, cfg.Db.Port, cfg.Db.Db)
  err = dbservices.Init(dsn)
  if err != nil {
    fmt.Println("Kapcsolati hiba: ", err)
    os.Exit(1)
  } else {
    fmt.Println("Kapcsolat OK.")
  }

  jobs, err := dbservices.GetJobs()
  if err != nil {
    fmt.Printf("Hiba a lekérdezéskor:", err)
  }
  for _, job := range jobs {
    fmt.Printf("ID: %d, Fájl: %s, Címek: %s, Statusz: %d, Probák: %d\n",
      job.ID, job.Filename, job.Cimek, job.Statusz, job.Probak)
  }

}