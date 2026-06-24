package main

import (
	"time"

	"github.com/Bloodward/pokedexcli/internal/pokeapi"
)

type config struct {
	pokeapiClient    pokeapi.Client
	nextLocationsURL *string
	prevLocationsURL *string
	caught           map[string]pokeapi.Pokemon
}

func main() {
	cfg := &config{
		pokeapiClient: pokeapi.NewClient(time.Hour, 5*time.Second),
		caught:        make(map[string]pokeapi.Pokemon),
	}
	startRepl(cfg)
}

/*
type cliCommand struct {
    name    string
    description string
    callback    func() error
}

func getCommands () map[string]cliCommand {
    return map[string]cliCommand{
        "help": {
            name: "help",
            description: "Displays a help message",
            callback: commandHelp,
        },
        "exit":{
            name: "exit",
            description: "Exit the Pokedex",
            callback: commandExit,
            },
        }
    }

func commandExit() error {
    fmt.Println("Closing the Pokedex... Goodbye!")
    os.Exit(0)
    return nil
}

func commandHelp() error {
    fmt.Println("Welcome to the Pokedex!")
    fmt.Println("Usage:")
    fmt.Println()

    for _, cmd := range getCommands() {
        fmt.Printf("%s: %s\n", cmd.name, cmd.description)
    }
    return nil
}

func main() {
    scanner := bufio.NewScanner(os.Stdin)
    commands := getCommands()

    for {
        fmt.Print("Pokedex > ")
        scanner.Scan()
        words := cleanInput(scanner.Text())
        if len(words) == 0 {
            continue
        }

        commandName := words[0]
        command, ok := commands[commandName]
        if !ok{
            fmt.Println("Unknown command")
            continue
        }
        if err := command.callback(); err !=nil{
            fmt.Println(err)
        }
    }
}
*/
