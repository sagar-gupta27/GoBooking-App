package eventhelper

import LOG "github.com/sagar-gupta27/gobooking/logger"

var idStore [10]byte

func GetID() (id int) {
	for i := 0; i < 10; i++ {

		if val := idStore[i]; val == 0xFF {
			continue
		} else {
			//which ever bit is free make id and return
			for bit := 0; bit < 8; bit++ {
				if val&(1<<bit) == 0 {
					idStore[i] = idStore[i] | (1 << bit) // set that bit marking used
					return 8*i + bit
				}
			}
		}
	}

	LOG.Print("IDs exhausted !")
	return 0
}

func FreeID(id int) {
	//get bucket no
	buckNo := id / 8
	bitNo := id % 8

	idStore[buckNo] = idStore[buckNo] & ^(1 << bitNo)
}
