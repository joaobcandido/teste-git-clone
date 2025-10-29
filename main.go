package main

import (
"fmt"
"os"
"path/filepath"
"strings"

git "github.com/go-git/go-git/v5"
)

func cloneAndFixPaths(repoURL, destDir string) error {
// Clona o repositório
fmt.Println("Clonando repositório...")
_, err := git.PlainClone(destDir, false, &git.CloneOptions{
	URL:      repoURL,
	Progress: os.Stdout,
})
if err != nil {
	return fmt.Errorf("erro ao clonar: %w", err)
}

// Percorre todos os arquivos e pastas
err = filepath.Walk(destDir, func(path string, info os.FileInfo, err error) error {
	if err != nil {
		return err
	}
	dir, file := filepath.Split(path)
	if strings.Contains(file, ":") {
		newFile := strings.ReplaceAll(file, ":", "_")
		newPath := filepath.Join(dir, newFile)
		fmt.Printf("Renomeando: %s -> %s\n", path, newPath)
		return os.Rename(path, newPath)
	}
	return nil
})
if err != nil {
	return fmt.Errorf("erro ao renomear arquivos: %w", err)
}

return nil
}

func main() {
repoURL := "https://github.com/joaobcandido/certificacao-aws-developer.git"
destDir := "./certificacao-aws-developer"

err := cloneAndFixPaths(repoURL, destDir)
if err != nil {
	fmt.Println("Erro:", err)
} else {
	fmt.Println("Clone e ajuste de paths concluído!")
}
}