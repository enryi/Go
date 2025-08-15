package main
import "fmt"
// Scrivere un programma clessidra.go che mostri una clessidra (animata) che scandisce un countdown.
// Esempio di cosa viene visualizzato per una clessidra che misura un tempo di 2 secondi
// al tempo 0 (i due strati di "sabbia" sono nel cono superiore ):

// \***/
//  \*/
//  / \
// /   \


// al tempo 1 (uno strato di "sabbia" è nel cono superiore, l'altro è sceso in quello inferiore):

// \   /
//  \*/
//  / \
// /***\


// al tempo 2 (i due strati di "sabbia" sono nel cono inferiore ):

// \   /
//  \ /
//  /*\
// /***\


// Il tempo (numero di secondi) va letto da stdin.
// La dimensione della clessidra è funzione del numero di secondi.
// Trovate qui le indicazioni su come impostare il programma.
// Partite progettando la funzione che restituisce una singola riga dell'interno della clessidra, che potrà essere piena o vuota 
// (la lunghezza della riga varia a seconda del numero di secondi iniziale e del tempo trascorso)

// // rigaClessidra restituisce la una singola riga di sabbia o di non sabbia (interna alla clessidra)
// // accetta lunghezza, stato di sabbia o no, carattere da usare per la sabbia;
// // usare le funzioni di strings (senza usare il for)
// func rigaClessidra(length int, sand bool, sandChar byte) string {


// e usate la funzione main per invocarla e testarla.

// Progettate poi la funzione che disegna tutta la clessidra

// // funzione che disegna tutta la clessidra,
// // per ogni riga, il cono e l'aria o la sabbia,
// // accetta altezza, secondi passati dallo start, char per la sabbia
// // l'altezza sara` il numero di secondi totali
// // e sara` l'altezza di ciascun "cono"
// // usate (altezza * 2 + 1) come base per il "cono"
// func clessidra(height int, time int, char byte)


// e usate la funzione main per invocarla e testarla,
// dapprima una sola volta e poi in un ciclo che disegna le
// varie clessidre all'avanzare del tempo (una per secondo).

// Per ultimare il progetto vi saranno utili queste due funzioni (potete copiarle così come sono):

// // Funzione che fa il clear dello schermo
// // importare "os/exec"
// func cancella() {
//    cmd := exec.Command("clear")
//    cmd.Stdout=os.Stdout
//    cmd.Run()
// }



// // Funzione che attende
// // time.Sleep(time.Duration(n_seconds) * time.Second)
// // (o time.Millisecond, time.Nanosecond....)
// func attendi(n_seconds float64){
//    time.Sleep(time.Duration(n_seconds) * time.Second)
// }


// Infatti la funzione main dovrà chiamare la funzione che disegna la clessidra in un ciclo temporizzato, cancellando 
// lo schermo tra un disegno e l'altro.
func main() {
	fmt.Print()
}