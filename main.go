package main

import (
	"context"
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/1ampa55ag3/OctoMark/internal/app"
	"github.com/1ampa55ag3/OctoMark/internal/pdfengine"
)

func main() {
	openPath := flag.String("open", "", "启动时自动加载的 PDF 路径")
	qaUIOut := flag.String("qa-ui", "", "无头渲染当前 UI 2x 截图至指定 PNG 路径并退出")
	qaMode := flag.String("qa-mode", "single", "无头 UI 截图模式: single | batch | dialog")
	cliTest := flag.Bool("cli-test", false, "无头单份水印加密测试: --cli-test <src.pdf> <dst.pdf>")
	cliBatch := flag.Bool("cli-batch-test", false, "无头批量分发+一人一密+台账测试: --cli-batch-test <src.pdf> <outDir>")
	flag.Parse()

	defer pdfengine.SharedEngine().Close()

	if *cliTest {
		args := flag.Args()
		if len(args) < 2 {
			log.Fatalf("用法: octomarkgo --cli-test <src.pdf> <dst.pdf>")
		}
		runCLISingleTest(args[0], args[1])
		return
	}

	if *cliBatch {
		args := flag.Args()
		if len(args) < 2 {
			log.Fatalf("用法: octomarkgo --cli-batch-test <src.pdf> <outDir>")
		}
		runCLIBatchTest(args[0], args[1])
		return
	}

	if *qaUIOut != "" {
		runQAUI(*qaUIOut, *openPath, *qaMode)
		return
	}

	state := app.NewState()
	initialPDF := *openPath
	if initialPDF == "" && len(flag.Args()) > 0 {
		initialPDF = flag.Args()[0]
	}

	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:                "OctoMarkGo",
			Width:                1200,
			Height:               790,
			MinWidth:             960,
			MinHeight:            640,
			TitleBarStyle:        mygo.TitleBarHiddenInset,
			TrafficLightPosition: &mygo.Point{X: 26, Y: 29},
			TitleBarHeight:       46,
			Content:              ui.View(state.View),
		})
		state.AttachWindow(win)
		if initialPDF != "" {
			state.LoadDocumentAsync(initialPDF)
		}
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func runQAUI(outPNG, pdfPath, mode string) {
	state := app.NewState()
	if mode == "batch" || mode == "dialog" {
		state.SwitchMode(int(pdfengine.ModeBatch))
		state.AppendParsedRecipients("1. 研发部\t张三\n2. 市场部\t李四\n王五、赵六")
	}
	if pdfPath != "" {
		if err := state.LoadDocumentSync(pdfPath); err != nil {
			log.Fatalf("加载测试 PDF 失败: %v", err)
		}
	}
	if mode == "dialog" {
		state.OpenBatchDialogForQA()
	} else if mode == "history" {
		state.OpenHistoryDialogForQA()
	}

	img := ui.Render(state.View, 1200, 790, 2.0)
	if err := os.MkdirAll(filepath.Dir(outPNG), 0o755); err != nil {
		log.Fatalf("创建目录失败: %v", err)
	}
	f, err := os.Create(outPNG)
	if err != nil {
		log.Fatalf("创建 PNG 失败: %v", err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatalf("编码 PNG 失败: %v", err)
	}
	fmt.Printf("QA_UI_OK path=%s size=%dx%d\n", outPNG, img.Bounds().Dx(), img.Bounds().Dy())
}

func runCLISingleTest(src, dst string) {
	cfg := pdfengine.DefaultConfig()
	cfg.PrimaryText = "内部资料 严禁外传"
	cfg.IncludeDate = true
	cfg.ColorChoice = pdfengine.ColorBlue
	cfg.Opacity = 0.14
	cfg.FontSize = 24
	cfg.AngleDegrees = 20
	cfg.Density = pdfengine.DensityMedium
	cfg.FlattenAntiRemoval = true
	cfg.LockPermissions = true
	cfg.AllowsPrinting = true

	res, err := pdfengine.ExportSingle(context.Background(), src, dst, cfg, func(p pdfengine.ExportProgress) {
		if p.Completed == p.Total || p.Completed == 1 || p.Completed%6 == 0 {
			fmt.Printf("  progress %d/%d: %s\n", p.Completed, p.Total, p.Message)
		}
	})
	if err != nil {
		log.Fatalf("单份导出失败: %v", err)
	}
	fmt.Printf("CLI_SINGLE_OK outputs=%v size=%s elapsed=%.2fs\n",
		res.OutputPaths, pdfengine.FormatBytes(res.TotalBytes), res.Elapsed.Seconds())
}

func runCLIBatchTest(src, outDir string) {
	rawList := "1. 研发中心\t张三\n2. 产品部\t李四\n③ 王五、张三、非法/名:字*测试\n赵六"
	parsed := pdfengine.ParseRecipients(rawList)
	fmt.Printf("PARSED_RECIPIENTS (%d): %s\n", len(parsed), strings.Join(parsed, " | "))

	cfg := pdfengine.DefaultConfig()
	cfg.PrimaryText = "仅供 {对象} 内部专阅"
	cfg.IncludeDate = true
	cfg.IncludeTrackingCode = true
	cfg.GenerateAuditCSV = true
	cfg.PerRecipientPassword = true
	cfg.ColorChoice = pdfengine.ColorGray
	cfg.Quality = pdfengine.QualityBalanced
	cfg.FlattenAntiRemoval = true
	cfg.LockPermissions = true
	cfg.AllowsPrinting = false

	res, err := pdfengine.ExportBatch(context.Background(), src, outDir, parsed, cfg, nil)
	if err != nil {
		log.Fatalf("批量导出失败: %v", err)
	}
	fmt.Printf("CLI_BATCH_OK count=%d csv=%s size=%s elapsed=%.2fs\n",
		len(res.OutputPaths), res.AuditCSV, pdfengine.FormatBytes(res.TotalBytes), res.Elapsed.Seconds())
}
