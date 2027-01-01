package sync

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/kznagamori/MarkViewKit/internal/licenses"
)

// targetSystems は、生成ライブラリが対応する OS（GOOS の値）。
var targetSystems = []string{"windows", "darwin", "linux"}

// wailsPrefix は、生成ライブラリに含めない Wails のモジュールのパスの先頭。
const wailsPrefix = "github.com/wailsapp/"

// moduleFile は、go mod edit -json の出力のうち、使うもの。
type moduleFile struct {
	Go        string
	Toolchain string
	Require   []struct{ Path, Version string }
	Replace   []struct {
		Old, New struct{ Path, Version string }
	}
}

// prepareModules は、go.mod と go.sum を作り、markview/ が使うモジュールをパスの順に返す（D-13）。
// g.dir は work/ で、markview/ の Go のファイルは、先に書いておく。source は同期元のルート。
func prepareModules(ctx context.Context, g goCommand, source fs.FS) ([]licenses.Module, error) {
	// run は、go コマンドを実行し、失敗を fail の形にする。中断は、そのまま返す。
	run := func(fail func(error) *failure, goos string, args ...string) ([]byte, error) {
		out, err := g.run(ctx, goos, args...)
		if err == nil {
			return out, nil
		}
		if stopped := ctx.Err(); stopped != nil {
			return nil, stopped
		}
		return nil, fail(err)
	}
	readModuleFile := func() (mod moduleFile, err error) {
		out, err := run(failUpstream, "", "mod", "edit", "-json")
		if err != nil {
			return mod, err
		}
		if err := json.Unmarshal(out, &mod); err != nil {
			return mod, failUpstream(fmt.Errorf("go mod edit -json の出力を読めません: %w", err))
		}
		return mod, nil
	}

	// 1. 同期元の go.mod と go.sum を置き、モジュール名を変える。
	for _, name := range []string{TargetGoMod, TargetGoSum} {
		data, err := fs.ReadFile(source, name)
		if err != nil {
			return nil, failUpstream(fmt.Errorf("同期元の %s を読めません: %w", name, err))
		}
		if err := os.WriteFile(filepath.Join(g.dir, name), data, 0o644); err != nil {
			return nil, failWrite(err)
		}
	}
	if _, err := run(failUpstream, "", "mod", "edit", "-module="+modulePath); err != nil {
		return nil, err
	}
	before, err := readModuleFile()
	if err != nil {
		return nil, err
	}
	if len(before.Replace) > 0 {
		var problems []error
		for _, r := range before.Replace {
			problems = append(problems, fmt.Errorf("同期元の go.mod に replace があります: %s => %s", r.Old.Path, r.New.Path))
		}
		return nil, failUpstream(errors.Join(problems...))
	}

	// 2. 埋め込むファイルを、仮に置く。本物は、ライセンスの走査の後に書く。
	if err := os.WriteFile(filepath.Join(g.dir, TargetLibrary, TargetLicenses), nil, 0o644); err != nil {
		return nil, failWrite(err)
	}

	// 3. パッケージを取得する。
	if _, err := run(failPackages, "", "mod", "download"); err != nil {
		return nil, err
	}

	// 4. 対応する OS のそれぞれで、使うモジュールを集める。
	used := map[string]licenses.Module{}
	for _, goos := range targetSystems {
		out, err := run(failUpstream, goos, "list", "-deps", "-json=Module", "./"+TargetLibrary+"/...")
		if err != nil {
			return nil, err
		}
		if err := collectModules(used, out); err != nil {
			return nil, failUpstream(fmt.Errorf("go list の出力を読めません: %w", err))
		}
	}
	modules := slices.SortedFunc(maps.Values(used), func(a, b licenses.Module) int { return cmp.Compare(a.Path, b.Path) })

	// 5. 使わないモジュールを除く。足りない import は 4 で分かるので、ここでの失敗は取得の失敗とみなす。
	if _, err := run(failPackages, "", "mod", "tidy"); err != nil {
		return nil, err
	}

	// 6. バージョンが変わっていないことを確かめる。
	after, err := readModuleFile()
	if err != nil {
		return nil, err
	}
	if err := compareModules(before, after, modules); err != nil {
		return nil, failUpstream(err)
	}
	return modules, nil
}

// collectModules は、go list -json の出力 list から、標準ライブラリとメインモジュールのほかを used に加える。
func collectModules(used map[string]licenses.Module, list []byte) error {
	for decoder := json.NewDecoder(bytes.NewReader(list)); ; {
		var pkg struct {
			Module *struct { // 標準ライブラリでは nil
				Path, Version, Dir string
				Main               bool
			}
		}
		if err := decoder.Decode(&pkg); errors.Is(err, io.EOF) {
			return nil
		} else if err != nil {
			return err
		}
		if m := pkg.Module; m != nil && !m.Main {
			used[m.Path] = licenses.Module{Path: m.Path, Version: m.Version, Dir: m.Dir}
		}
	}
}

// compareModules は、go mod tidy の後の go.mod が条件に合うかを調べ、違いをすべて集めて返す。
func compareModules(before, after moduleFile, modules []licenses.Module) error {
	var problems []error
	add := func(format string, args ...any) { problems = append(problems, fmt.Errorf(format, args...)) }
	if after.Go != before.Go {
		add("go.mod の go の行が同期元と違います: %q（同期元は %q）", after.Go, before.Go)
	}
	if after.Toolchain != before.Toolchain {
		add("go.mod の toolchain の行が同期元と違います: %q（同期元は %q）", after.Toolchain, before.Toolchain)
	}
	versions := map[string]string{}
	for _, r := range after.Require {
		versions[r.Path] = r.Version
		if strings.HasPrefix(r.Path, wailsPrefix) {
			add("Wails のモジュールを使っています: %s %s", r.Path, r.Version)
		}
	}
	for _, m := range modules {
		switch version, ok := versions[m.Path]; {
		case !ok:
			add("使うモジュールが go.mod にありません: %s %s", m.Path, m.Version)
		case version != m.Version:
			add("モジュールのバージョンが同期元と違います: %s %s（同期元は %s）", m.Path, version, m.Version)
		}
	}
	return errors.Join(problems...)
}
