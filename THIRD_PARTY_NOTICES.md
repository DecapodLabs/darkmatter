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

All listed Go dependencies use permissive OSI-approved licenses (`MIT`, `BSD-3-Clause`, and Public Domain SQLite) with zero copyleft obligations and zero external runtime toolchains required on supported platforms. Full upstream license texts are retained in the pinned Go module cache for the exact versions above.
