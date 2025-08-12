// rinfetch GO implementation
package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"text/template"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
	"golang.org/x/term"
)

// getAsciiArtArray 将 Charset 和 Colorset 转换为数组以供坐标调用
func getAsciiArtArray() ([][]rune, [][]string) {
	// 按行分割
	charsetLines := strings.Split(Charset, "\n")
	colorsetLines := strings.Split(Colorset, "\n")

	var chars [][]rune
	var colors [][]string

	// 字符集：逐行去除首尾空格并按行 append
	for _, line := range charsetLines {
		line = strings.TrimSpace(line)
		chars = append(chars, []rune(line))
	}

	// 颜色集：逐行分割为数组并按行 append 构成二维数组
	for i := range colorsetLines {
		colors = append(colors, strings.Fields(colorsetLines[i]))
	}

	return chars, colors
}

// printColoredString 输出着色的字符串
func printColoredString(str string, color string) {
	fmt.Printf("\033[38;2;%sm%s\033[0m", color, str)
}

// printColoredString 输出着色的 rune 类型宽字符
func printColoredRune(charW rune, color string) {
	fmt.Printf("\033[38;2;%sm%c\033[0m", color, charW)
}

// fillInformation 获取系统信息并填入 Information 字段
func fillInformation(informationString string) string {

	// 获取系统信息
	hostname, _ := os.Hostname()      // 主机名
	hostInfo, _ := host.Info()        // 主机
	cpuInfo, _ := cpu.Info()          // CPU
	memInfo, _ := mem.VirtualMemory() // 内存

	// 获取 CPU 名称
	cpuModel := strings.ReplaceAll(cpuInfo[0].ModelName, "(TM)", "")
	cpuModel = strings.ReplaceAll(cpuModel, "(R)", "")

	// Shell 信息
	ppid := os.Getppid()
	cmd := exec.Command("powershell", "-Command", fmt.Sprintf("(Get-Process -Id %d).Name", ppid))
	output, _ := cmd.Output()

	// Platform 和 PlatformVersion
	osName := fmt.Sprintf("%s %s", hostInfo.Platform, hostInfo.PlatformVersion)

	// 内存信息
	memUsage := fmt.Sprintf("%.0fMB / %.0fMB", float64(memInfo.Used)/1024/1024, float64(memInfo.Total)/1024/1024)

	// 构造填入 Information template 的 map 对象
	data := map[string]string{
		"BC":        fmt.Sprintf("\033[38;2;%sm", BorderColor),
		"TC":        fmt.Sprintf("\033[38;2;%sm", TitleColor),
		"IC":        fmt.Sprintf("\033[38;2;%sm", ItemColor),
		"RS":        "\033[0m",
		"hostname":  hostname,
		"os":        osName,
		"kernel":    hostInfo.KernelVersion,
		"shell":     strings.TrimSpace(string(output)),
		"cpu":       cpuModel,
		"memory":    memUsage,
		"memoryBar": getMemoryBar(memInfo.Used, memInfo.Total, MemoryBarWidth),
	}

	// 生成并填入模板
	tmpl := template.Must(template.New("Information").Parse(informationString))
	var buf bytes.Buffer
	errBuf := tmpl.Execute(&buf, data)

	if errBuf != nil {
		return ""
	}

	return buf.String()
}

// 获取终端缓冲区尺寸
func getSize() (int, int) {
	width, height, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		panic(err)
	}

	return height, width
}

// 获取 MemoryBar
func getMemoryBar(used uint64, total uint64, length int) string {

	percentage := float64(used) / float64(total)

	if length < 7 {
		return fmt.Sprintf("%.0f%%", percentage*100)
	}

	barLength := length - 4 // 空格，百分比占 4 个字符
	usedLength := int(float64(barLength)*percentage) + 1

	var barColor string

	if percentage <= 0.7 {
		barColor = MemoryBarLowForeground
	} else if percentage > 0.7 && percentage < 0.85 {
		barColor = MemoryBarMediumForeground
	} else {
		barColor = MemoryBarHighForeground
	}

	result := ""

	for i := range barLength {
		if i+1 < usedLength {
			result += fmt.Sprintf("\033[38;2;%sm%c\033[0m", barColor, MemoryBar)
		} else if i+1 == usedLength {
			result += fmt.Sprintf("\033[38;2;%sm%c\033[0m", barColor, MemoryBarDivider)
		} else {
			result += fmt.Sprintf("\033[38;2;%sm%c\033[0m", MemoryBarBackground, MemoryBar)
		}
	}

	result += fmt.Sprintf(" \u001B[38;2;%sm%.0f%%\u001B[0m", TitleColor, percentage*100)

	return result
}

func main() {
	_, consoleWidth := getSize()

	if consoleWidth >= AsciiWidth+GapSize+max(TitleWidth, InformationWidth) {
		// NORMAL

		runes, colors := getAsciiArtArray()      // 获取 AsciiArt 并按行分割
		titleLines := strings.Split(Title, "\n") // 获取 Title 并按行分割

		infoString := fillInformation(Information)
		infoLines := strings.Split(infoString, "\n")   // 获取 Information 并按行分割
		rightLines := append(titleLines, infoLines...) // 拼接右侧 Title 和 Information

		rightLength := len(rightLines)             // 获取右侧 Title 和 Information 的总高度
		mainLength := max(len(runes), rightLength) // 判断左右两侧最大高度

		// fmt.Print("right: ", rightLength, "\n")
		// fmt.Print("main: ", mainLength, "\n")

		for i := range mainLength {
			// fmt.Printf("%3d", i)

			if i < len(runes) {
				for j := range AsciiWidth {
					// 逐个遍历 runes，坐标上与 colors 构成映射
					if j < len(runes[i]) {
						// j 在该行 AsciiArt 宽以内时，输出该 AsciiArt 字符
						printColoredRune(runes[i][j], colors[i][j])
					} else {
						// j 大于 AsciiArt 宽度，输出占位符
						fmt.Print(" ")
					}
					//fmt.Printf("\ni:%d j:%d color:[%s]\n",i,j, colors[i][j])
				}
			} else {
				// i 大于 AsciiArt 高度，输出占位符
				fmt.Print(strings.Repeat(" ", AsciiWidth))
			}

			if i < rightLength {
				// i 在右侧高度以内，输出该行

				gap := strings.Repeat(" ", GapSize)
				thisLine := fmt.Sprintf("%s%s", gap, rightLines[i])

				if i < len(titleLines) {
					printColoredString(thisLine, TitleColor)
				} else {
					fmt.Print(thisLine)
				}
			}

			fmt.Println()
		}
	} else if consoleWidth > InformationWidth {
		// SMALL

		titleLines := strings.Split(Title, "\n") // 获取 Title 并按行分割

		infoString := fillInformation(Information)
		infoLines := strings.Split(infoString, "\n") // 获取 Information 并按行分割

		for i, str := range append(titleLines, infoLines...) {
			if i < len(titleLines) {
				printColoredString(str, TitleColor)
			} else {
				fmt.Print(str)
			}
			fmt.Println()
		}
	} else {
		// TINY
		infoString := fillInformation(TinyInformation)
		fmt.Println(infoString)
	}

	fmt.Println()
}
