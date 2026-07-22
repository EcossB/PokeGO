package main

import (
	"bufio"
	"fmt"
	"os"
	"pokeGo/pokemon"
	"strconv"
	"strings"
)

func main() {

	for {

		showMenu()
		var choice int
		fmt.Scan(&choice)

		switch choice {
		case 1:

			name, tp, hp, ap, dp, err := getPokemonData()

			if err != nil {
				fmt.Println(err)
				return
			}

			pokemonCreated, _ := pokemon.New(name, tp, hp, ap, dp)
			errSave := pokemonCreated.SavePokemon()

			if errSave != nil {
				fmt.Println(errSave)
				return
			}

			fmt.Println("Pokemon created!!!")

		case 2:

			pokemonRetrieve, errGet := pokemon.GetAllPokemons()

			if errGet != nil {
				fmt.Println(errGet)
				return
			}

			showPokemonsLayout(pokemonRetrieve)

		case 3:
			pokemonRetrieve, errGet := pokemon.GetAllPokemons()

			if errGet != nil {
				fmt.Println(errGet)
				return
			}

			id, err := showPokemonsLayoutDelete(pokemonRetrieve)

			if err != nil {
				fmt.Println(err)
				return
			}

			errDel := pokemon.DeletePokemon(id)

			if errDel != nil {
				fmt.Println(errDel)
				return
			}

		case 4:
			fmt.Println("Bye!!!")
			return
		default:
			fmt.Println("Please enter a valid choice")
		}
	}

}

func getPokemonData() (string, string, float64, float64, float64, error) {

	name, err := getUserInput("Enter the pokemon name: ")
	tp, err := getUserInput("Enter the pokemon type: ")
	hp, err := getUserInput("Enter the pokemon health points: ")
	ap, err := getUserInput("Enter the pokemon attack points: ")
	dp, err := getUserInput("Enter the pokemon defense points: ")

	if err != nil {
		return "", "", 0, 0, 0, err
	}

	hpFloat := strToFloat(hp)
	apFloat := strToFloat(ap)
	dpFloat := strToFloat(dp)

	return name, tp, hpFloat, apFloat, dpFloat, nil

}

func strToFloat(str string) float64 {
	f, _ := strconv.ParseFloat(str, 64)
	return f
}

func getUserInput(prompt string) (string, error) {
	fmt.Print(prompt)

	reader := bufio.NewReader(os.Stdin)

	text, err := reader.ReadString('\n')

	if err != nil {
		return "", err
	}

	text = strings.TrimSuffix(text, "\n")
	text = strings.TrimSuffix(text, "\r")

	return text, nil
}

func showMenu() {
	fmt.Println("!!! Welcome to PokeGO!!!")
	fmt.Println("---------- Choose one of the following options: ----------")
	fmt.Println("1- Add a new Pokemon")
	fmt.Println("2- Show all Pokemon")
	fmt.Println("3- Delete a Pokemon")
	fmt.Println("4- Exit")
	fmt.Print("---------- Enter your choice: ")
}

func showPokemonsLayout(pokemonRetrieve []pokemon.Pokemon) {

	fmt.Println("-----------------LIST OF POKEMONS-----------------")

	fmt.Println("+-------+----------------------+------------+------+------+------+")
	fmt.Printf("| %-5s | %-20s | %-10s | %-4s | %-4s | %-4s |\n", "ID", "Nombre", "Tipo", "HP", "Ataque", "Def.")
	fmt.Println("+-------+----------------------+------------+------+------+------+")
	for i, p := range pokemonRetrieve {
		// 3. Agregamos el índice 'i' a la impresión con %-5d (d = dígito/entero)
		fmt.Printf("| %-5d | %-20s | %-10v | %-4v | %-4v | %-4v |\n",
			i, p.Name, p.Type, p.Hp, p.Ap, p.Dp)
	}
	fmt.Println("+-------+----------------------+------------+------+------+------+")
}

func showPokemonsLayoutDelete(pokemonRetrieve []pokemon.Pokemon) (int, error) {

	fmt.Println("+-------+----------------------+------------+------+------+------+")
	fmt.Printf("| %-5s | %-20s | %-10s | %-4s | %-4s | %-4s |\n", "ID", "Nombre", "Tipo", "HP", "Ataque", "Def.")
	fmt.Println("+-------+----------------------+------------+------+------+------+")
	for i, p := range pokemonRetrieve {
		// 3. Agregamos el índice 'i' a la impresión con %-5d (d = dígito/entero)
		fmt.Printf("| %-5d | %-20s | %-10v | %-4v | %-4v | %-4v |\n",
			i, p.Name, p.Type, p.Hp, p.Ap, p.Dp)
	}
	fmt.Println("+-------+----------------------+------------+------+------+------+")

	fmt.Print("Choose one of the following to delete:")

	id := bufio.NewScanner(os.Stdin)
	input := id.Text()
	idInt, _ := strconv.Atoi(input)

	return idInt, nil

}
