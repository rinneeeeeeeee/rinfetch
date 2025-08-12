# Rinne's fetch

<img src="img/screen.jpg" width="620px">

Rinfetch is a lightweight, highly customizable command-line tool
for Windows that works similarly to neofetch.

## Configuration

To reduce IO overhead, rinfetch doesn't use a configuration file. Instead, 
all configuration are located in `src/consts.go`. You can modify this file
and then recompile the program by running　`$ go build`.

### Fields in consts.go

Here are all fields and their descriptions in `consts.go`. To see examples,
please refer to the `src/consts.go` file in the source code.

|            Field            | Description                                                                                  |
|:---------------------------:|----------------------------------------------------------------------------------------------|
|          `Charset`          | Chracters of ASCII art at left.                                                              |
|         `Colorset`          | Colors of ASCII Art. Colors and characters are mapped by their coordinates.                  |
|           `Title`           | Title at top right.                                                                          |
|        `Information`        | Information at bottom right. It may contains some special template actions.                  |
|     `MemoryBarDivider`      | The character at the boundary between the foreground and background in the memory usage bar. |
|         `MemoryBar`         | Normal bar character of memory usage bar.                                                    |
|        `TitleColor`         | Color of title at top right.                                                                 |
|        `BorderColor`        | Color of information at bottom right's border.                                               |
|         `ItemColor`         | Color of information at bottom right's item.                                                 |
|  `MemoryBarLowForeground`   | Foreground color of the memory usage bar for low usage.                                      |
| `MemoryBarMediumForeground` | Foreground color of the memory usage bar for medium usage.                                   |
|  `MemoryBarHighForeground`  | Foreground color of the memory usage bar for high usage.                                     |
|    `MemoryBarBackground`    | Background color of the memory usage bar.                                                    |
|          `GapSize`          | The number of horizontal spaces on the left and right sides.                                 |
|        `AsciiWidth`         | The width of ASCII Art at left.                                                              |
|        `TitleWidth`         | The width of Title at top right.                                                             |
|     `InformationWidth`      | The width of Information at bottom right.                                                    |
|      `MemoryBarWidth`       | The width of MemoryBar.                                                                      |

### Template actions for information field

Some special strings (actions) in information are used for escaping
to display dynamic information. Below are all available actions.
To see examples, please refer to the `src/consts.go` file in the
source code.

|      Action      | Explanation                                                                                      |
|:----------------:|--------------------------------------------------------------------------------------------------|
|    `{{.BC}}`     | The text following this string will be colored with the border color.                            |
|    `{{.TC}}`     | The text following this string will be colored with the title color.                             |
|    `{{.IC}}`     | The text following this string will be colored with the item color.                              |
|    `{{.RS}}`     | Turn off coloring; the text following this tag will be displayed in the console's default color. |
| `{{.hostname}}`  | Hostname                                                                                         |
|    `{{.os}}`     | Os name                                                                                          |
|  `{{.kernel}}`   | Kernel version                                                                                   |
|   `{{shell}}`    | Shell which is using.                                                                            |
|    `{{.cpu}}`    | CPU model name.                                                                                  |
|  `{{.memory}}`   | Memory usage in format of `used/total`                                                           |
| `{{.memoryBar}}` | Memory usage bar                                                                                 |

You can also use Go’s `text/template` features to add other content in actions, for example, `{{printf "%-20s" .os}}` to control the display width of the OS name.

## Credits

+ [TheZoraiz/ascii-image-converter](https://github.com/TheZoraiz/ascii-image-converter)
+ [shirou/gopsutil](https://github.com/shirou/gopsutil)