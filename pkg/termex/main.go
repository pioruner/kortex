package termex

import (
	"context"
	"fmt"
	"net"
	"time"
)

type Termex struct {
	Id     string
	Name   string
	In_pv  float64
	Out_pv float64
	Sp     float64
	Cmd    int
}

const (
	wait = 0
	on   = 1
	off  = 5
	rIn  = 2
	rO   = 3
	wS   = 4
)

func connect(ctx context.Context) net.Conn {
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
			chl, err := net.Dial("tcp", port)
			if lme.Catch(err) {
				chl.SetDeadline(time.Time.Add(time.Now(), time.Millisecond*200))
				return chl
			}
		}
	}
}

func Start(ctx context.Context) {
	chl := connect(ctx)
	defer chl.Close()
	for i := 0; ; i++ {
		select {
		case <-ctx.Done():
			return
		default:
			if i == len(tx) {
				i = 0
			}
			cmd(tx[i], chl)
		}
	}
}

func cmd(tx Termex, chl net.Conn) {
	switch tx.Cmd {
	case wait:
		time.Sleep(time.Millisecond * 100)
	case on: //switch on
		if callCmd(chl, switchOn(tx.Id)) {
			tx.Cmd = wS
		}
	case rIn: //read in_pv
		if callCmd(chl, readIn(tx.Id)) {
			tx.Cmd = wS
		}
	case rO: //read out_pv
		if callCmd(chl, readOut(tx.Id)) {
			tx.Cmd = wS
		}
	case wS: //write sp
		if callCmd(chl, writeSp(tx.Id, tx.Sp)) {
			tx.Cmd = rIn
		}
	case off: //switch off
		if callCmd(chl, switchOff(tx.Id)) {
			tx.Cmd = wait
		}
	}
}

func callCmd(chl net.Conn, str []byte) bool {
	var buf []byte
	_, err := chl.Write(str)
	lme.Catch(err)
	time.Sleep(time.Millisecond * 200)
	n, err := chl.Read(buf)
	if lme.Catch(err) || n > 0 {
		update(buf)
	}
	return lme.Catch(err)
}

func update(buf []byte) {}

func switchOn(id string) []byte {
	return []byte(id + " SER WR 1\n")
}

func switchOff(id string) []byte {
	return []byte(id + " SER WR 0\n")
}

func readIn(id string) []byte {
	return []byte(id + "")
}

func readOut(id string) []byte {
	return []byte(id + "")
}

func writeSp(id string, sp float64) []byte {
	return []byte(id + " SP WR " + fmt.Sprintf("%f.2", sp) + "\n")
}
