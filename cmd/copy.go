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
	copyDest      string
	copyRecursive bool
	copyOverwrite bool
	copyPattern   string
	copyConfirm   bool
)

var copyCmd = &cobra.Command{
	Use:   "copy [source] [destination]",
	Short: "Copie des fichiers ou des répertoires",
	Long: `La commande copy permet de copier des fichiers ou des répertoires. avec diverses options de filtrage et de confirmation.
	Exemples :
	gofiles copy file.txt --dest ./backup/          # Copie un fichier
	gofiles copy --pattern="*.go" --dest ./backup/  # Copie tous les .go
	gofiles copy ./src --dest ./backup --recursive  # Copie récursive
	gofiles copy file.txt --dest ./backup --confirm # Avec confirmation`,

	Args: cobra.MinimumNArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		source := "."
		if len(args) > 0 {
			source = args[0]
		}
		destination := args[1]

		// Effectuer la copie
		if err := performCopy(source, destination); err != nil {
			fmt.Fprintf(os.Stderr, "Erreur lors de la copie: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Copie terminée avec succès vers %s \n", destination)
	},
}

func performCopy(source, dest string) error {
	if err := fileops.EnsureDir(dest); err != nil {
		return fmt.Errorf("erreur lors de la création du répertoire de destination: %v", err)
	}

	if info, err := os.Stat(source); err == nil && !info.IsDir() {
		return copySingleFile(source, dest)
	}

	if copyPattern != "" {
		return copyFilesWithPattern(source, dest, copyPattern)
	}

	if copyRecursive {
		return copyDirectory(source, dest)
	}

	return fmt.Errorf("pour copier un répertoire, utilisez l'option --recursive")
}

func copySingleFile(src, dest string) error {

	if fileops.IsDirectory(dest) {
		dest = filepath.Join(dest, filepath.Base(src))
	}

	if _, err := os.Stat(dest); err == nil && !copyOverwrite {
		if copyConfirm {
			fmt.Printf("Le fichier %s existe déjà. Voulez-vous le remplacer? (y/n): ", dest)
			var response string
			fmt.Scanln(&response)
			if strings.ToLower(response) != "y" && strings.ToLower(response) != "yes" {
				return fmt.Errorf("copie annulée par l'utilisateur")
			}
		} else {
			return fmt.Errorf("le fichier %s existe déjà. Utilisez --overwrite pour le remplacer", dest)
		}
	}

	return fileops.CopyFile(src, dest)
}

func copyFilesWithPattern(source, dest, pattern string) error {

	options := fileops.ListOptions{
		Recursive:  copyRecursive,
		ShowHidden: false,
		Pattern:    pattern,
	}

	files, err := fileops.ListFiles(source, options)
	if err != nil {
		return fmt.Errorf("erreur lors de la liste des fichiers: %v", err)
	}

	copiedCount := 0
	for _, file := range files {
		if file.IsDir {
			continue
		}

		relPath, err := filepath.Rel(source, file.Path)
		if err != nil {
			continue
		}

		destPath := filepath.Join(dest, relPath)
		if err := fileops.EnsureDir(filepath.Dir(destPath)); err != nil {
			return fmt.Errorf("erreur lors de la création du répertoire de destination: %v", err)
		}

		if verbose {
			fmt.Printf("Copie de %s vers %s\n", file.Path, destPath)
		}

		if err := fileops.CopyFile(file.Path, destPath); err != nil {
			fmt.Fprintf(os.Stderr, "Erreur lors de la copie de %s: %v\n", file.Path, err)
			continue
		}
		copiedCount++
	}

	fmt.Printf("%d fichiers(s) copié(s)\n", copiedCount)
	return nil
}

func copyDirectory(source, dest string) error {
	return filepath.Walk(source, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}

		destPath := filepath.Join(dest, relPath)

		if info.IsDir() {
			return fileops.EnsureDir(destPath)
		} else {
			if verbose {
				fmt.Printf("Copie: %s -> %s\n", path, destPath)
			}
			return fileops.CopyFile(path, destPath)
		}
	})
}

func init() {
	rootCmd.AddCommand(copyCmd)

	copyCmd.Flags().BoolVarP(&copyRecursive, "recursive", "r", false, "Copie récursive")
	copyCmd.Flags().BoolVar(&copyOverwrite, "overwrite", false, "Ecraser les fichiers existants")
	copyCmd.Flags().StringVarP(&copyPattern, "pattern", "p", "", "Pattern de fichiers à copier")
	copyCmd.Flags().BoolVar(&copyConfirm, "confirm", false, "Demander confirmation avant écrasement")
}
