package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/RouanLaporal/GoFiles/internal/fileops"
	"github.com/spf13/cobra"
)

var (
	moveDest      string
	moveRecursive bool
	moveOverwrite bool
	movePattern   string
	moveConfirm   bool
)

var moveCmd = &cobra.Command{
	Use:   "move [source] [destination]",
	Short: "Déplace des fichiers ou des répertoires",
	Long: `La commande move permet de déplacer des fichiers ou des répertoires. avec diverses options de filtrage et de confirmation.
	Exemples :
	gofiles move file.txt ./backup/          # Copie un fichier
	gofiles move --pattern="*.go" ./backup/  # Copie tous les .go
	gofiles move ./src ./backup --recursive  # Copie récursive
	gofiles move file.txt ./backup --confirm # Avec confirmation`,

	Args: cobra.MinimumNArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		source := "."
		if len(args[0]) > 0 {
			source = args[0]
		}

		destination := args[1]

		// Effectue la modification
		if err := performMove(source, destination); err != nil {
			fmt.Fprintf(os.Stderr, "Erreur lors du déplacement: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Déplacement terminée avec succès vers %s \n", destination)
	},
}

func performMove(source, destination string) error {
	if err := fileops.EnsureDir(destination); err != nil {
		return fmt.Errorf("erreur lors de la création du répertoire de destination: %v", err)
	}

	if info, err := os.Stat(source); err == nil && !info.IsDir() {
		return moveSingleFile(source, destination)
	}

	if movePattern != "" {
		return moveFilesWithPattern(source, destination, pattern)
	}

	if moveRecursive {
		return moveDirectory(source, destination)
	}

	return fmt.Errorf("pour déplacer un répertoire, utilisez l'option --recursive")
}

func moveSingleFile(source, destination string) error {

	if fileops.IsDirectory(destination) {
		destination = filepath.Join(destination, filepath.Base(source))
	}

	if _, err := os.Stat(destination); err == nil && !moveOverwrite {
		if moveConfirm {
			fmt.Printf("Le fichier %s existe déjà. Voulez-vous le remplacer ? (y/n): ", destination)
			var response string
			fmt.Scanln(&response)
			if strings.ToLower(response) != "y" && strings.ToLower(response) != "yes" {
				return fmt.Errorf("déplacement annulée par l'utilisateur")
			}
		} else {
			return fmt.Errorf("le fichier %s existe déjà. utilisez --overwrite pour le remplacer", destination)
		}
	}

	return fileops.MoveFile(source, destination)
}

func moveFilesWithPattern(source, destination, pattern string) error {
	options := fileops.ListOptions{
		Recursive:  moveRecursive,
		ShowHidden: false,
		Pattern:    pattern,
	}

	files, err := fileops.ListFiles(source, options)
	if err != nil {
		return fmt.Errorf("erreur lors de la liste des fichiers: %v", err)
	}

	movedCount := 0
	for _, file := range files {
		if file.IsDir {
			continue
		}

		relPath, err := filepath.Rel(source, file.Path)
		if err != nil {
			continue
		}

		destPath := filepath.Join(destination, relPath)
		if err := fileops.EnsureDir(filepath.Dir(destPath)); err != nil {
			return fmt.Errorf("erreur lors de la création du répertoire de destination: %v", err)
		}

		if verbose {
			fmt.Printf("Copie de %s vers %s\n", file.Path, destPath)
		}

		if err := fileops.MoveFile(file.Path, destPath); err != nil {
			fmt.Fprintf(os.Stderr, "Erreur lors du déplacement de %s: %v\n", file.Path, err)
			continue
		}
		movedCount++
	}

	fmt.Printf("%d fichier(s) déplacé(s)\n", movedCount)
	return nil
}

func moveDirectory(source, destination string) error {
	return filepath.Walk(source, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}

		destPath := filepath.Join(destination, relPath)

		if info.IsDir() {
			return fileops.EnsureDir(destPath)
		} else {
			if verbose {
				fmt.Printf("Déplacement: %s -> %s\n", path, destPath)
			}
			return fileops.MoveFile(path, destPath)
		}
	})
}

func init() {
	rootCmd.AddCommand(moveCmd)

	rootCmd.Flags().BoolVarP(&moveRecursive, "recursive", "r", false, "Déplacement récursif")
	rootCmd.Flags().BoolVar(&moveOverwrite, "overwwrite", false, "Ecraser les fichiers existants")
	rootCmd.Flags().StringVarP(&movePattern, "pattern", "p", "", "Pattern de fichiers à déplacer")
	rootCmd.Flags().BoolVar(&moveConfirm, "confirm", false, "Demander confirmation avant écrasement")
}
