package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	// Variables globales pour les flags persistants
	verbose bool
	cfgFile string
	version bool
)

// rootCmd représente la commande de base quand appelée sans sous-commandes
var rootCmd = &cobra.Command{
	Use:   "gofiles",
	Short: "Un gestionnaire de fichiers CLI puissant",
	Long: `GoFiles est un outil en ligne de commande qui vous permet de gérer
	vos fichiers efficacement. Il offre des fonctionnalités comme la liste,
	la copie, la recherche et la compression de fichiers.

	Exemples d'utilisation :
	gofiles list --ext=go
	gofiles copy --pattern="*.txt" --dest=./backup
	gofiles search --name="*config*"`,

	// Cette fonction s'exécute quand la commande racine est appelée
	Run: func(cmd *cobra.Command, args []string) {
		if version {
			fmt.Println("GoFiles version 1.0.0")
			return
		}
		fmt.Println("Bienvenue dans GoFiles!")
		fmt.Println("Utilisez 'gofiles --help' pour voir toutes les commandes disponibles.")
	},
}

// Execute ajoute toutes les commandes enfant à la commande racine et définit les flags
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	// Flags persistants (disponibles pour toutes les sous-commandes)
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Affichage verbeux")
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "fichier de configuration (défaut: $HOME/.gofiles.yaml)")

	// Flags locaux (seulement pour la commande racine)
	rootCmd.Flags().BoolVarP(&version, "version", "V", false, "Afficher la version")
}
