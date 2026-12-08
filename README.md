# GoFiles

GoFiles est un outil en ligne de commande écrit en Go pour parcourir et copier
des fichiers et des répertoires. Il s'appuie sur Cobra pour organiser ses
commandes et propose des options de filtrage, de tri et de formatage.

## Fonctionnalités

- Lister le contenu d'un répertoire, avec filtrage par extension ou motif.
- Choisir un parcours récursif et inclure les fichiers cachés.
- Trier les résultats par nom, taille ou date de modification.
- Afficher les résultats en format simple, détaillé ou JSON.
- Copier des fichiers, des répertoires de manière récursive, ou des fichiers
  correspondant à un motif.
- Contrôler le remplacement des fichiers existants.

## Prérequis

- Go 1.26.5 ou version compatible avec le module.

## Utilisation

Depuis le répertoire du projet :

```sh
go run . --help
go run . --version
```

### Lister des fichiers

```sh
go run . list .
go run . list ./documents --recursive --hidden
go run . list ./src --ext go --sort name --format detailed
go run . list ./documents --pattern '*.txt' --format json
```

Les valeurs de tri sont `name`, `size` et `date`. Les formats de sortie sont
`simple`, `detailed` et `json`.

### Copier des fichiers

```sh
go run . copy ./rapport.txt ./sauvegarde
go run . copy ./src ./sauvegarde --recursive
go run . copy ./src ./sauvegarde --pattern '*.go' --recursive
```

Pour remplacer un fichier existant, utilisez `--overwrite`. L'option
`--confirm` demande une confirmation avant le remplacement.

### Options globales

- `-v`, `--verbose` : afficher des informations supplémentaires.
- `--config` : indiquer un fichier de configuration.
- `-V`, `--version` : afficher la version de GoFiles.

## Développement

Exécuter les tests du module :

```sh
go test ./...
```
