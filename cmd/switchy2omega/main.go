package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"switchy2omega/internal/convert"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "错误:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("switchy2omega", flag.ContinueOnError)
	fs.SetOutput(stderr)
	inPath := fs.String("in", "", "SwitchySharp 备份文件路径（.bak）")
	outPath := fs.String("out", "", "输出的 ZeroOmega 备份文件路径")
	if err := fs.Parse(args); err != nil {
		return err
	}

	if *inPath == "" || *outPath == "" {
		fs.Usage()
		return errors.New("必须同时指定 -in 和 -out")
	}

	inData, err := os.ReadFile(*inPath)
	if err != nil {
		return fmt.Errorf("读取输入文件失败: %w", err)
	}

	outData, err := convert.ConvertBytes(inData)
	if err != nil {
		return fmt.Errorf("转换失败: %w", err)
	}

	if err := os.WriteFile(*outPath, outData, 0644); err != nil {
		return fmt.Errorf("写入输出文件失败: %w", err)
	}

	fmt.Fprintf(stdout, "转换完成: %s -> %s\n", *inPath, *outPath)
	return nil
}
