package main
import (
	"fmt"
	"strconv"
	"math/rand"
	"time"
)
type carta struct {
	valore string
	seme string
}
func punteggio(carta string, punt int) int {
	c, err := strconv.Atoi(carta)
	if err != nil {
		switch(carta) {
		case"Q","K","J":
			return 10
		case "A":
			if punt+11 > 21 {
				return 1
			}
			return 11
		}
	}
	return c
}
func pescaCarta(mazzo[] carta) (string,string,[]carta){
	v := mazzo[0].valore
	s := mazzo[0].seme
	mazzo = mazzo[1:]
	return v,s,mazzo
}
func partita(punt int, mazzo[] carta, mazzi[] string) (int, []carta, []string){
	valore,seme,mazzo := pescaCarta(mazzo)
	punt += punteggio(valore,punt)
	mazzi = append(mazzi, (valore + " " + seme))
	return punt,mazzo,mazzi
}
func creaMazzo(mazzo[] carta, valori string, semi string) []carta {
	var tempMazzo carta
	tempMazzo.seme = semi
	tempMazzo.valore = valori
	mazzo = append(mazzo, tempMazzo)
	return mazzo
}
func mescolaMazzo(mazzo[] carta) []carta {
	for i := range mazzo {
		rand.Seed(time.Now().UnixNano())
    	carta := rand.Intn(51)
		temp := mazzo[i]
		mazzo[i] = mazzo[carta]
		mazzo[carta] = temp
	}
	return mazzo
}
func main() {
	semi := []string {"♥️","♦️","♣️","♠️"}
	valori := []string {"A","2","3","4","5","6","7","8","9","10","J","Q","K"}
	var mazzo[] carta
	var mazzoPlayer[] string
	var mazzoBanco[] string
	player, banco := 0,0
	v,p := 0,0
	s := ""
	myloop:
	for {
		fmt.Print("Vuoi giocare? s/n: ")
		fmt.Scan(&s)
		bj := false
		finita := false
		if s == "s" {
			for i := range semi {
				for j := range valori {
					mazzo = creaMazzo(mazzo,valori[j],semi[i])
				}
			}
			mazzo = mescolaMazzo(mazzo)
			for {
				if player == 0 && banco == 0 {
					player,mazzo,mazzoPlayer = partita(player,mazzo,mazzoPlayer)
					banco,mazzo,mazzoBanco = partita(banco,mazzo,mazzoBanco)
					banco,mazzo,mazzoBanco = partita(banco,mazzo,mazzoBanco)
				}
				fmt.Println("Banco: ", mazzoBanco[0], " ?")
				fmt.Print("Player: ")
				for i := range mazzoPlayer {
					if i == 0 {
						fmt.Print(" ", mazzoPlayer[i])
					} else {
						fmt.Print("\t", mazzoPlayer[i])
					}
				}
				if player == 21 {
					fmt.Println("\nIl player ha fatto blackJack! ")
					bj = true
				} else if player > 21 {
					fmt.Print("Hai sballato: ")
					finita = true
				} else {
					fmt.Print("\nVuoi pescare? s/n: ")
					fmt.Scan(&s)
				}
				if s == "s" && !bj && !finita{
					player,mazzo,mazzoPlayer = partita(player,mazzo,mazzoPlayer)
				} else {
					fmt.Println("Il banco ha svelato la seconda carta!")
					fmt.Println("Banco: ", mazzoBanco[0], " ", mazzoBanco[1])
					for {
						if player > banco && banco < 21{
							banco,mazzo,mazzoBanco = partita(banco,mazzo,mazzoBanco)
							fmt.Print("Banco: ")
							for i := range mazzoBanco {
								if i == 0 {
									fmt.Print(" ", mazzoBanco[i])
								} else {
									fmt.Print("\t", mazzoBanco[i])
								}
							}
							fmt.Print("\n")
						} else if banco > 21 {
							fmt.Print("\nIl banco ha sballato: ")
							break
						} else if banco == 21 {
							fmt.Print("\nIl banco ha fatto blackjack: ")
							break
						} else {
							break
						}
					}
					if player > banco && player <= 21 || banco > 21{
						fmt.Print("Hai vinto!")
						v++
						break
					} else if banco > player && banco <= 21 || player > 21{
						fmt.Print("Hai perso!")
						p++
						break
					} else if banco == player {
						fmt.Print("Hai pareggiato!")
						break
					}
				}
			}
		} else {
			break myloop
		}
		player, banco = 0,0
		mazzoBanco = mazzoBanco[:0]
		mazzoPlayer = mazzoPlayer[:0]
		mazzo = mazzo[:0]
		fmt.Print("\n\n")
	}
	fmt.Print("Gioco finito hai vinto ", v , " volte e hai perso ", p , " volte!")
}