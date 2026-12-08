package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/RouanLaporal/GoFiles/internal/fileops"
	"github.com/spf13/cobra"
)

var (
	// Variables pour les flags de la commande list
	extension    string
	recursive    bool
	showHidden   bool
	sortBy       string
	outputFormat string
	pattern      string
)

// listCmd représente la commande list
var listCmd = &cobra.Command{
	Use:   "list [répertoire]",
	Short: "Liste les fichiers dans un répertoire",
	Long: `La commande list affiche le contenu d'un répertoire avec diverses options
	de filtrage et de formatage.

	Exemples :
	gofiles list                    # Liste le répertoire courant
	gofiles list /home/user/docs    # Liste un répertoire spécifique
	gofiles list --ext=go           # Liste seulement les fichiers .go
	gofiles list --recursive        # Liste récursivement
	gofiles list --hidden           # Inclut les fichiers cachés`,

	// Validation des arguments
	Args: cobra.MaximumNArgs(1),

	//Fonction principale de la commande
	Run: func(cmd *cobra.Command, args []string) {
		// Déterminer le répertoire à lister
		dir := "."
		if len(args) > 0 {
			dir = args[0]
		}

		// Créer les options
		options := fileops.ListOptions{
			Recursive:  recursive,
			ShowHidden: showHidden,
			Extension:  extension,
			SortBy:     sortBy,
			Pattern:    pattern,
		}

		// Lister les fichiers
		files, err := fileops.ListFiles(dir, options)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Erreur lors du listage: %v\n", err)
			os.Exit(1)
		}

		// Trier les fichiers
		sortFiles(files, sortBy)

		// Afficher les fichiers
		displayFiles(files, outputFormat)
	},
}

func sortFiles(files []fileops.FileInfo, sortBy string) {
	switch sortBy {
	case "size":
		sort.Slice(files, func(i, j int) bool {
			return files[i].Size < files[j].Size
		})
	case "date":
		sort.Slice(files, func(i, j int) bool {
			return files[i].ModTime.Before(files[j].ModTime)
		})
	case "name":
		fallthrough
	default:
		sort.Slice(files, func(i, j int) bool {
			return strings.ToLower(files[i].Name) < strings.ToLower(files[j].Name)
		})
	}
}

func displayFiles(files []fileops.FileInfo, format string) {
	switch format {
	case "detailed":
		displayDetailed(files)
	case "json":
		displayJSON(files)
	default:
		displaySimple(files)
	}
}

func displaySimple(files []fileops.FileInfo) {
	for _, file := range files {
		if file.IsDir {
			fmt.Printf("%s\n", file.Path)
		} else {
			fmt.Println(file.Path)
		}
	}
}

func displayDetailed(files []fileops.FileInfo) {
	fmt.Printf("%-10s %-12s %-20s %s\n", "PERMISSIONS", "TAILLE", "DATE", "NOM")
	fmt.Println(strings.Repeat("-", 70))

	for _, file := range files {
		permissions := file.Mode.String()
		size := formatSize(file.Size)
		date := file.ModTime.Format("2006-01-02 15:04:05")
		name := file.Name

		if file.IsDir {
			name += "/"
		}
		fmt.Printf("%-10s %-12s %-20s %s\n", permissions, size, date, name)
	}
}

func displayJSON(files []fileops.FileInfo) {
	fmt.Println("[")
	for i, file := range files {
		fmt.Printf("  {\n")
		fmt.Printf("    \"name\": \"%s\",\n", file.Name)
		fmt.Printf("    \"path\": \"%s\",\n", file.Path)
		fmt.Printf("    \"size\": %d,\n", file.Size)
		fmt.Printf("    \"is_dir\": %t,\n", file.IsDir)
		fmt.Printf("	\"modified\": \"%s\",\n", file.ModTime.Format(time.RFC3339))
		if i < len(files)-1 {
			fmt.Println("  },")
		} else {
			fmt.Println("  }")
		}
	}
	fmt.Println("]")
}

func listFiles(dir string) error {
	if verbose {
		fmt.Printf("Listage du répertoire: %s\n", dir)
		fmt.Printf("Extension filtrée: %s\n", extension)
		fmt.Printf("Récursif: %v\n", recursive)
		fmt.Printf("Fichiers cachés: %v\n", showHidden)
	}

	if extension != "" {
		regexp, err := regexp.Compile(`^[a-zA-Z0-9_.-]+$`)
		if err != nil {
			return fmt.Errorf("Erreur lors de la compilation de l'expression régulière: %v", err)
		}
		fmt.Printf("Vérification de l'extension: %s\n", extension)
		if !regexp.MatchString(extension) {
			return fmt.Errorf("Erreur: L'extension '%s' contient des caractères invalides", extension)
		}
	}

	return filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		//Ignorer les fichiers cachés si l'option n'est pas activée
		if !showHidden && strings.HasPrefix(info.Name(), ".") {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		// Filtrer par extension si spécifié
		if extension != "" && !strings.HasSuffix(info.Name(), "."+extension) {
			return nil
		}

		// Ne pas descendre récursivement si pas demandé
		if !recursive && info.IsDir() && path != dir {
			return filepath.SkipDir
		}

		// Afficher le fichier
		if outputFormat == "detailed" {
			fmt.Printf("%s\t%d\t%s\n", info.Mode(), info.Size(), path)
		} else {
			fmt.Println(path)
		}

		return nil
	})
}

func formatSize(size int64) string {
	if size < 1024 {
		return fmt.Sprintf("%d B", size)
	} else if size < 1024*1024 {
		return fmt.Sprintf("%.1f KB", float64(size)/1024)
	} else if size < 1024*1024*1024 {
		return fmt.Sprintf("%.1f MB", float64(size)/(1024*1024))
	} else {
		return fmt.Sprintf("%.1f GB", float64(size)/(1024*1024*1024))
	}
}

func init() {
	rootCmd.AddCommand(listCmd)

	// Définir les flags pour la commande list
	listCmd.Flags().StringVarP(&extension, "ext", "e", "", "Filtrer par extension (ex: go, txt)")
	listCmd.Flags().BoolVarP(&recursive, "recursive", "r", false, "Listage récursif")
	listCmd.Flags().BoolVarP(&showHidden, "hidden", "H", false, "Inclure les fichiers cachés")
	listCmd.Flags().StringVarP(&sortBy, "sort", "s", "name", "Trier par: name, size, date")
	listCmd.Flags().StringVarP(&outputFormat, "format", "f", "simple", "Format de sortie: simple, detailed")
	listCmd.Flags().StringVarP(&pattern, "pattern", "p", "", "Filtrer par pattern (ex: *.txt)")
}
