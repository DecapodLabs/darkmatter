# Third-Party Notices & Licenses

Darkmatter is developed by DecapodLabs.
Copyright (c) 2026 DecapodLabs. The client is licensed under the [MIT License](LICENSE).

Darkmatter release packages can include the following
open-source components created by DecapodLabs, each distributed under the MIT License:

---

## 1. Decapod
- Repository: https://github.com/DecapodLabs/decapod
- License: MIT License

Copyright (c) 2026 Alex H. Raber

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.

---

## 2. Pincher
- Repository: https://github.com/DecapodLabs/pincher
- License: MIT License

Copyright (c) 2026 Decapod Labs

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.

---

## 3. Amnion
- Repository: https://github.com/DecapodLabs/amnion
- License: MIT License

Copyright (c) 2026 Decapod Labs

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.


---

## 4. Compiled Go Module Dependencies Audit

The static pure-Go (`CGO_ENABLED=0`) Darkmatter executable embeds zero runtime npm/Node dependencies and links only the audited Go modules pinned in `go.mod`:

| Module | Pinned Version | SPDX License | Attribution |
| --- | --- | --- | --- |
| `github.com/dustin/go-humanize` | `v1.1.0` | `MIT` | Dustin Sallings |
| `github.com/google/uuid` | `v1.6.0` | `BSD-3-Clause` | Google Inc. |
| `github.com/mattn/go-isatty` | `v0.0.24` | `MIT` | Yasuhiro Matsumoto |
| `github.com/ncruces/go-strftime` | `v1.1.0` | `MIT` | Nuno Cruces |
| `github.com/remyoudompheng/bigfft` | `v0.0.0-20230129092748-24d4a6f8daec` | `BSD-3-Clause` | The Go Authors |
| `golang.org/x/sys` | `v0.49.0` | `BSD-3-Clause` | The Go Authors |
| `modernc.org/libc` | `v1.80.1` | `BSD-3-Clause` | The Libc Authors |
| `modernc.org/mathutil` | `v1.7.1` | `BSD-3-Clause` | The mathutil Authors |
| `modernc.org/memory` | `v1.12.1` | `BSD-3-Clause` | The Memory Authors |
| `modernc.org/sqlite` | `v1.64.0` | `BSD-3-Clause` (embeds SQLite, Public Domain) | The Sqlite Authors |
| `github.com/charmbracelet/bubbletea` | `v1.3.11` | `MIT` | Copyright (c) 2020-2025 Charmbracelet, Inc |
| `github.com/charmbracelet/lipgloss` | `v1.1.1` | `MIT` | Copyright (c) 2021-2023 Charmbracelet, Inc |
| `github.com/charmbracelet/x/ansi` | `v0.10.1` | `MIT` | Copyright (c) 2023 Charmbracelet, Inc. |
| `github.com/charmbracelet/x/term` | `v0.2.1` | `MIT` | Copyright (c) 2023 Charmbracelet, Inc. |
| `github.com/creack/pty` | `v1.1.24` | `MIT` | Copyright (c) 2011 Keith Rarick |
| `github.com/rivo/uniseg` | `v0.4.7` | `MIT` | Copyright (c) 2019 Oliver Kuederle |
| `github.com/aymanbagabas/go-osc52/v2` | `v2.0.1` | `MIT` | Copyright (c) 2022 Ayman Bagabas |
| `github.com/charmbracelet/colorprofile` | `v0.2.3-0.20250311203215-f60798e515dc` | `MIT` | Copyright (c) 2020-2024 Charmbracelet, Inc |
| `github.com/charmbracelet/x/cellbuf` | `v0.0.13-0.20250311204145-2c3ea96c31dd` | `MIT` | Copyright (c) 2023 Charmbracelet, Inc. |
| `github.com/erikgeiser/coninput` | `v0.0.0-20211004153227-1c3628e74d0f` | `MIT` | Copyright (c) 2021 Erik G. |
| `github.com/lucasb-eyer/go-colorful` | `v1.2.0` | `MIT` | Copyright (c) 2013 Lucas Beyer |
| `github.com/mattn/go-localereader` | `v0.0.1` | `MIT` | Yasuhiro Matsumoto |
| `github.com/mattn/go-runewidth` | `v0.0.16` | `MIT` | Copyright (c) 2016 Yasuhiro Matsumoto |
| `github.com/muesli/ansi` | `v0.0.0-20230316100256-276c6243b2f6` | `MIT` | Copyright (c) 2021 Christian Muehlhaeuser |
| `github.com/muesli/cancelreader` | `v0.2.2` | `MIT` | Copyright (c) 2022 Erik Geiser and Christian Muehlhaeuser |
| `github.com/muesli/termenv` | `v0.16.0` | `MIT` | Copyright (c) 2019 Christian Muehlhaeuser |
| `github.com/xo/terminfo` | `v0.0.0-20220910002029-abceb7e1c41e` | `MIT` | Copyright (c) 2016 Anmol Sethi |
| `golang.org/x/text` | `v0.3.8` | `BSD-3-Clause` | Copyright (c) 2009 The Go Authors. All rights reserved. |

## Terminal dependency licenses

The MIT terms below apply to the MIT-licensed terminal modules listed above. The pseudo-terminal package is used for tests.

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.

### golang.org/x/text

Copyright (c) 2009 The Go Authors. All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google Inc. nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

---

### @xterm/xterm 6.0.0 & @xterm/addon-fit 0.11.0 (MIT License)

Vendored embedded frontend terminal emulator assets (`web/vendor/xterm/xterm.mjs`,
`web/vendor/xterm/xterm.css`, `web/vendor/xterm/addon-fit.mjs`).

Copyright (c) 2014-2026 The xterm.js authors. All rights reserved.
Copyright (c) 2012-2013 Christopher Jeffrey (https://github.com/chjj/)

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
