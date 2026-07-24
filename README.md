# Welcome to GoDex!

This is an interactive, in-terminal pokedex app. Currently it supports location exploration as well as catching, and inspecting pokemon.

Current supported commands:
- help: provides a list of all currently available commands.
- catch [pokemon name]: Attempts to catch a pokemon using the exp yeild as a metric for catch rate.
- inspect [pokemon name]: Inspects a given pokemon if it is currently registered in your Pokedex.
- pokedex: Lists all pokemon currently in your Pokedex.
- explore [location]: lists all of the available pokemon in a given location.
- map: provides a list of 20 locations.
- mapb: goes back one iteration of map to list earlier locations.
- exit: exits the program.

Potential future features:
- A way to store your captured pokemon for future use (currently your dex resets after exiting).
- Location tracking: allows you to set your location to a specific area.

Potential future commands:
- move [location]: Moves you to the desired location.
- encounter: Randomly encounters a pokemon from your current location.