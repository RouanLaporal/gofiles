package fileops

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type FileInfo struct {
	Name      string
	Path      string
	Size      int64
	Mode      os.FileMode
	ModTime   time.Time
	IsDir     bool
	Extension string
}

type ListOptions struct {
	Recursive  bool
	ShowHidden bool
	Extension  string
	SortBy     string
	Pattern    string
}

func ListFiles(dir string, options ListOptions) ([]FileInfo, error) {
	var files []FileInfo

	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return nil, fmt.Errorf("le répertoire '%s' n'existe pas", dir)
	}

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		//Ignorer les fichiers cachés si l'option n'est pas activée
		if !options.ShowHidden && strings.HasPrefix(info.Name(), ".") {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		// Filtrer par extension si spécifié
		if options.Extension != "" {
			if !strings.HasSuffix(strings.ToLower(info.Name()), "."+strings.ToLower(options.Extension)) {
				return nil
			}
		}

		// Filtrer par pattern si spécifié
		if options.Pattern != "" {
			matched, _ := filepath.Match(options.Pattern, info.Name())
			if !matched {
				return nil
			}
		}

		// Ne pas descendre récursivement si pas demandé
		if !options.Recursive && info.IsDir() && path != dir {
			return filepath.SkipDir
		}

		// Créer FileInfo
		fileInfo := FileInfo{
			Name:      info.Name(),
			Path:      path,
			Size:      info.Size(),
			Mode:      info.Mode(),
			ModTime:   info.ModTime(),
			IsDir:     info.IsDir(),
			Extension: strings.ToLower(filepath.Ext(info.Name())),
		}

		files = append(files, fileInfo)
		return nil
	})

	return files, err

}

func CopyFile(src, dst string) error {
	// Ouvrir le fichier source
	source, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("erreur lors de l'ouverture du fichier source: %v", err)
	}
	defer source.Close()

	// Créer le fichier destination
	destination, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("erreur lors de la création du fichier destination: %v", err)
	}
	defer destination.Close()

	// Copier le contenu
	_, err = io.Copy(destination, source)
	if err != nil {
		return fmt.Errorf("erreur lors de la copie du fichier: %v", err)
	}

	// Copier les permissions
	sourceInfo, err := os.Stat(src)
	if err != nil {
		return fmt.Errorf("erreur lors de la récupération des informations du fichier source: %v", err)
	}
	err = os.Chmod(dst, sourceInfo.Mode())
	if err != nil {
		return fmt.Errorf("erreur lors de la copie des permissions: %v", err)
	}
	return nil
}

func MoveFile(src, dst string) error {
	// Essayer d'abord un rename (plus rapide)
	err := os.Rename(src, dst)
	if err == nil {
		return nil
	}

	// Si le rename échoue, copier puis supprimer
	err = CopyFile(src, dst)
	if err != nil {
		return fmt.Errorf("erreur lors de la copie du fichier: %v", err)
	}

	err = os.Remove(src)
	if err != nil {
		return fmt.Errorf("erreur lors de la suppression du fichier source: %v", err)
	}
	return nil
}

func EnsureDir(path string) error {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		err := os.MkdirAll(path, 0755)
		if err != nil {
			return fmt.Errorf("erreur lors de la création du répertoire: %v", err)
		}
	}
	return nil
}

func GetFileSize(path string) (int64, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

func IsDirectory(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}

func SafeRemove(path string, confirm bool) error {
	if confirm {
		fmt.Printf("Êtes-vous sûr de vouloir supprimer '%s'? (y/n): ", path)
		var response string
		fmt.Scanln(&response)
		if strings.ToLower(response) != "y" && strings.ToLower(response) != "yes" {
			return fmt.Errorf("Suppression annulée.")
		}
	}
	return os.Remove(path)
}
