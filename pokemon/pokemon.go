package pokemon

import (
	"encoding/json"
	"errors"
	"os"
	"pokeGo/fileUtility"

	"github.com/Pallinder/go-randomdata"
)

const filename = "pokemon.json"

type Pokemon struct {
	Id   int     `json:"id"`
	Name string  `json:"name"`
	Type string  `json:"type"`
	Hp   float64 `json:"hp"`
	Ap   float64 `json:"ap"`
	Dp   float64 `json:"dp"`
}

func New(name, tp string, hp, ap, dp float64) (Pokemon, error) {

	if name == "" || tp == "" {
		return Pokemon{}, errors.New("name or type is empty")
	}

	return Pokemon{Name: name, Type: tp, Hp: hp, Ap: ap, Dp: dp}, nil

}

func (p Pokemon) SavePokemon() error {

	/*1- we take all the pokemons saved before to overwrite the file*/
	pokemonStored, errGetAll := GetAllPokemons()

	if errGetAll != nil {
		return errGetAll
	}

	/*2- we generate a random number as a id*/
	randomId := randomdata.Number(10000)

	/*3- we assign the random id to the Id property*/
	p.Id = randomId

	/*4- we add the new pokemon*/
	pokemonStored = append(pokemonStored, p)

	/*We convert the array in a json.*/
	jsonValue, err := json.Marshal(pokemonStored)

	if err != nil {
		return err
	}

	/*We save or overwrite the file with the new pokemon.*/
	return fileUtility.Save(filename, jsonValue)

}

func GetAllPokemons() ([]Pokemon, error) {

	jsonReceive, err := fileUtility.GetFromFile(filename)

	if errors.Is(err, os.ErrNotExist) {
		return []Pokemon{}, err
	} else if err != nil {
		return nil, err
	}

	var pokemonStats []Pokemon

	errJson := json.Unmarshal(jsonReceive, &pokemonStats)

	if errJson != nil {
		return nil, errJson
	}

	return pokemonStats, nil

}

func DeletePokemon(id int) error {
	pokemonStored, errGetAll := GetAllPokemons()

	if errGetAll != nil {
		return errGetAll
	}

	// 1. VALIDACIÓN CRÍTICA: Verificamos que el ID exista en nuestro slice
	if id < 0 || id >= len(pokemonStored) {
		return errors.New("invalid pokemon id: out of bounds")
	}

	pokemonStored = append(pokemonStored[:id], pokemonStored[id+1:]...)

	jsonValue, err := json.Marshal(pokemonStored)

	if err != nil {
		return err
	}

	return fileUtility.Save(filename, jsonValue)

}
