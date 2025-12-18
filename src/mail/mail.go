package mail

import (
	"fmt"
	"besbmailserver/types"
	"besbmailserver/log"
	"strings"
)

var (
	smtpServer string
)

func Init(c *types.Config) {
	smtpServer = c.Mail.Server
}

func Processmail(filename string, cimstr string)  error {
	cimek := strings.Split(cimstr, ";")
	for _, email :=range(cimek) {
		log.Logmessage(fmt.Sprintf("A Processmail() küldi a %s fájlt %s címre %s szerveren.", filename, strings.TrimSpace(email), smtpServer), 1)
	}
	return nil
}