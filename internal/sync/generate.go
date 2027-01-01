package sync

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
)

// plannedFile は、取り込みの一覧から決めた、作る1つのファイル。
type plannedFile struct {
	item   Item
	source string // 同期元のパス。加えるファイルでは空
	target string // markview/ からの相対パス
}

// resolvePlan は、tag の版で使う項目を、作るファイルの一覧にする。同期元にないものは、すべて集めて返す。
func resolvePlan(source fs.FS, plan Plan, tag string) ([]plannedFile, error) {
	var files []plannedFile
	var problems []error
	for _, item := range plan.Items {
		applies, err := item.AppliesTo(tag)
		if err != nil {
			return nil, err
		}
		if !applies {
			continue
		}
		if item.Source == "" {
			files = append(files, plannedFile{item: item, target: item.Target})
			continue
		}
		found, err := findSources(source, item)
		if err != nil {
			return nil, err
		}
		if len(found) == 0 {
			problems = append(problems, fmt.Errorf("同期元に %s がありません", item.Source))
		}
		files = append(files, found...)
	}
	return files, errors.Join(problems...)
}

// findSources は、項目の Source に当たるファイルを、名前の順に返す。テストのファイルは除く。
func findSources(source fs.FS, item Item) ([]plannedFile, error) {
	dir, recursive := strings.CutSuffix(item.Source, "/**")
	direct := false
	if !recursive {
		dir, direct = strings.CutSuffix(item.Source, "/*")
	}
	if !recursive && !direct {
		info, err := fs.Stat(source, item.Source)
		if errors.Is(err, fs.ErrNotExist) || err == nil && info.IsDir() {
			return nil, nil
		}
		return []plannedFile{{item, item.Source, item.Target}}, err
	}
	var files []plannedFile
	err := fs.WalkDir(source, dir, func(name string, d fs.DirEntry, err error) error {
		switch {
		case name == dir && errors.Is(err, fs.ErrNotExist):
			return fs.SkipAll
		case err != nil:
			return err
		case d.IsDir() && direct && name != dir:
			return fs.SkipDir
		case d.IsDir() || strings.HasSuffix(name, "_test.go"):
			return nil
		}
		files = append(files, plannedFile{item, name, path.Join(item.Target, strings.TrimPrefix(name, dir+"/"))})
		return nil
	})
	slices.SortFunc(files, func(a, b plannedFile) int { return strings.Compare(a.source, b.source) })
	return files, err
}
