package main

import (
	"fmt"
	"net/http"
)

var page = `<!DOCTYPE html>
<html lang="es">
<head>
  <meta charset="UTF-8">
  <title>Analizador Semántico — if</title>
  <style>
    body { font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; margin: 30px; background-color: #f4f4f9; }
    h1 { color: #343a40; }
    .subtitle { color: #6c757d; font-size: 0.95em; margin-top: -10px; margin-bottom: 25px; }

    .form-group { margin-bottom: 15px; }
    label { display: block; font-weight: bold; margin-bottom: 5px; }
    textarea {
      width: 100%; padding: 10px; border-radius: 5px; border: 1px solid #ccc;
      font-size: 1em; font-family: monospace; box-sizing: border-box; resize: vertical; height: 180px;
    }
    button { margin-top: 10px; padding: 10px 25px; cursor: pointer; background-color: #007bff;
      color: white; border: none; border-radius: 5px; font-weight: bold; font-size: 1em; }
    button:hover { background-color: #0056b3; }

    .resultado { margin-top: 30px; }
    table { width: 100%; border-collapse: collapse; background: white; box-shadow: 0 2px 5px rgba(0,0,0,0.1); margin-bottom: 20px; }
    th, td { border: 1px solid #ddd; padding: 11px 13px; text-align: left; vertical-align: middle; }
    th { background-color: #e9ecef; color: #333; }
    tr:nth-child(even) { background-color: #f8f9fa; }
    .token { font-family: monospace; font-weight: bold; font-size: 1.05em; }
    .valido   { color: #28a745; font-weight: bold; }
    .invalido { color: #dc3545; font-weight: bold; }
    .advertencia { color: #fd7e14; font-weight: bold; }

    .resumen { margin-bottom: 20px; padding: 12px 18px; border-radius: 5px; font-size: 1em; }
    .resumen.ok    { background-color: #d4edda; border: 1px solid #28a745; color: #155724; }
    .resumen.error { background-color: #f8d7da; border: 1px solid #dc3545; color: #721c24; }

    /* Colores por fase */
    .fase-declaracion { border-left: 4px solid #007bff; }
    .fase-condicion   { border-left: 4px solid #e83e8c; }
    .fase-cuerpo      { border-left: 4px solid #28a745; }
    .fase-else        { border-left: 4px solid #6f42c1; }

    .leyenda { display: flex; flex-wrap: wrap; gap: 10px; margin-bottom: 15px; }
    .leyenda-item { display: flex; align-items: center; gap: 6px; font-size: 0.88em; }
    .leyenda-color { width: 14px; height: 14px; border-radius: 3px; }

    .codigo-ejemplo { background: white; border-radius: 5px; box-shadow: 0 2px 5px rgba(0,0,0,0.1);
      padding: 14px 18px; font-family: monospace; font-size: 0.92em; margin-bottom: 20px;
      white-space: pre; color: #343a40; border-left: 4px solid #007bff; }
    .hint { color: #6c757d; font-size: 0.88em; margin-top: 6px; }
  </style>
</head>
<body>
  <h1>Analizador Semántico — <code>if</code></h1>
  <p class="subtitle">Compiladores — Validación semántica de sentencias if / if-else</p>

  <div class="form-group">
    <label for="codigo">Escribe tu código:</label>
    <textarea id="codigo" placeholder="int x = 10
bool activo = true

if (x > 5) {
    x = 1
}"></textarea>
  </div>

  <button onclick="analizar()">Analizar</button>
  <div class="resultado" id="resultado"></div>

  <script>

    // ── Tokenizador simple ────────────────────────────────────────────
    function tokenizar(linea) {
      // Devuelve array de tokens de la línea
      return linea.trim().match(/\"[^\"]*\"|[a-zA-Z_]\w*|[0-9]+\.?[0-9]*|==|!=|<=|>=|[<>!=()+\-*/{}]|true|false/g) || [];
    }

    // ── Inferir tipo de un valor literal ─────────────────────────────
    function inferirTipo(valor) {
      if (valor === "true" || valor === "false") return "bool";
      if (/^\".*\"$/.test(valor)) return "string";
      if (/^\d+\.\d+$/.test(valor)) return "float";
      if (/^\d+$/.test(valor)) return "int";
      return null; // es una variable, se resuelve después
    }

    // ── Analizador principal ──────────────────────────────────────────
    function analizar() {
      const codigo = document.getElementById("codigo").value;
      const resultadoDiv = document.getElementById("resultado");

      if (!codigo.trim()) {
        resultadoDiv.innerHTML = "<p style='color:#dc3545;font-weight:bold;'>⚠ Escribe código para analizar.</p>";
        return;
      }

      const lineas = codigo.split("\n");
      const tablaSimbolos = {}; // nombre → tipo
      const errores = [];
      const filas = [];

      let i = 0;
      while (i < lineas.length) {
        const linea = lineas[i].trim();

        // Ignorar vacías y comentarios
        if (!linea || linea.startsWith("//")) { i++; continue; }

        // ── Declaración: tipo nombre = valor ─────────────────────────
        const declMatch = linea.match(/^(int|float|string|bool)\s+([a-zA-Z_]\w*)\s*=\s*(.+)$/);
        if (declMatch) {
          const [, tipo, nombre, valorRaw] = declMatch;
          const valor = valorRaw.trim();
          const tipoValor = inferirTipo(valor) || (tablaSimbolos[valor] ? tablaSimbolos[valor] : "desconocido");

          let err = null;
          if (tablaSimbolos[nombre]) {
            err = ` + "`" + `"${nombre}" ya fue declarada como ${tablaSimbolos[nombre]}` + "`" + `;
            errores.push(err);
          } else if (tipoValor !== "desconocido" && tipoValor !== tipo) {
            err = ` + "`" + `tipo incompatible: se declara ${tipo} pero el valor es ${tipoValor}` + "`" + `;
            errores.push(err);
          } else {
            tablaSimbolos[nombre] = tipo;
          }

          filas.push({
            fase: "Declaración",
            clase: "fase-declaracion",
            linea: i + 1,
            lexema: linea,
            descripcion: ` + "`" + `Declara variable <strong>${nombre}</strong> de tipo <strong>${tipo}</strong>` + "`" + `,
            semantica: err
              ? ` + "`" + `<span class="invalido">✘ ${err}</span>` + "`" + `
              : ` + "`" + `<span class="valido">✔ ${nombre} : ${tipo} registrada en tabla de símbolos</span>` + "`" + `
          });
          i++; continue;
        }

        // ── Sentencia if ──────────────────────────────────────────────
        const ifMatch = linea.match(/^if\s*\((.+)\)\s*\{?\s*$/);
        if (ifMatch) {
          const condicion = ifMatch[1].trim();
          const erroresIf = [];

          // Analizar condición semánticamente
          const condTokens = condicion.match(/[a-zA-Z_]\w*|[0-9]+\.?[0-9]*|\"[^\"]*\"|==|!=|<=|>=|[<>]/g) || [];

          // Verificar que la condición no esté vacía
          if (!condicion) {
            erroresIf.push("condición vacía");
          } else {
            // Buscar variables en la condición y verificar que estén declaradas
            condTokens.forEach(tok => {
              if (/^[a-zA-Z_]\w*$/.test(tok) && tok !== "true" && tok !== "false") {
                if (!tablaSimbolos[tok]) {
                  erroresIf.push(` + "`" + `variable "${tok}" no declarada` + "`" + `);
                }
              }
            });

            // Verificar compatibilidad de tipos en la condición (izq op der)
            const opMatch = condicion.match(/^(.+?)\s*(==|!=|<=|>=|<|>)\s*(.+)$/);
            if (opMatch) {
              const [, izq, op, der] = opMatch;
              const tipoIzq = tablaSimbolos[izq.trim()] || inferirTipo(izq.trim());
              const tipoDer = tablaSimbolos[der.trim()] || inferirTipo(der.trim());
              if (tipoIzq && tipoDer && tipoIzq !== tipoDer) {
                erroresIf.push(` + "`" + `tipos incompatibles en condición: ${tipoIzq} ${op} ${tipoDer}` + "`" + `);
              }
            }
          }

          erroresIf.forEach(e => errores.push(` + "`" + `if (línea ${i+1}): ${e}` + "`" + `));
          filas.push({
            fase: "Condición if",
            clase: "fase-condicion",
            linea: i + 1,
            lexema: linea,
            descripcion: ` + "`" + `Condición: <code>${condicion}</code>` + "`" + `,
            semantica: erroresIf.length === 0
              ? ` + "`" + `<span class="valido">✔ Condición válida</span>` + "`" + `
              : erroresIf.map(e => ` + "`" + `<span class="invalido">✘ ${e}</span>` + "`" + `).join("<br>")
          });

          // Recolectar cuerpo del if
          i++;
          let cuerpoLineas = [];
          while (i < lineas.length && !lineas[i].trim().startsWith("}")) {
            const cl = lineas[i].trim();
            if (cl && !cl.startsWith("//")) cuerpoLineas.push({ texto: cl, num: i + 1 });
            i++;
          }

          // Verificar cuerpo no vacío
          if (cuerpoLineas.length === 0) {
            errores.push(` + "`" + `if (línea ${i}): bloque vacío` + "`" + `);
            filas.push({
              fase: "Cuerpo if",
              clase: "fase-cuerpo",
              linea: i,
              lexema: "{ }",
              descripcion: "Bloque de sentencias del if",
              semantica: ` + "`" + `<span class="invalido">✘ El bloque if está vacío</span>` + "`" + `
            });
          } else {
            cuerpoLineas.forEach(cl => {
              const asignMatch = cl.texto.match(/^([a-zA-Z_]\w*)\s*=\s*(.+)$/);
              let semCuerpo = "";
              if (asignMatch) {
                const [, varNom, valRaw] = asignMatch;
                const val = valRaw.trim();
                if (!tablaSimbolos[varNom]) {
                  errores.push(` + "`" + `cuerpo if (línea ${cl.num}): "${varNom}" no declarada` + "`" + `);
                  semCuerpo = ` + "`" + `<span class="invalido">✘ "${varNom}" no está declarada</span>` + "`" + `;
                } else {
                  const tipoEsperado = tablaSimbolos[varNom];
                  const tipoVal = inferirTipo(val) || (tablaSimbolos[val] ? tablaSimbolos[val] : null);
                  if (tipoVal && tipoVal !== tipoEsperado) {
                    errores.push(` + "`" + `cuerpo if (línea ${cl.num}): asignación incompatible — ${varNom}:${tipoEsperado} = ${tipoVal}` + "`" + `);
                    semCuerpo = ` + "`" + `<span class="invalido">✘ tipo incompatible: ${varNom} es ${tipoEsperado}, se asigna ${tipoVal}</span>` + "`" + `;
                  } else {
                    semCuerpo = ` + "`" + `<span class="valido">✔ Asignación válida — ${varNom} : ${tipoEsperado}</span>` + "`" + `;
                  }
                }
              } else {
                semCuerpo = ` + "`" + `<span class="valido">✔ Sentencia registrada</span>` + "`" + `;
              }
              filas.push({
                fase: "Cuerpo if",
                clase: "fase-cuerpo",
                linea: cl.num,
                lexema: cl.texto,
                descripcion: "Sentencia dentro del if",
                semantica: semCuerpo
              });
            });
          }

          // Cierre } del if
          const lineaCierre = lineas[i] ? lineas[i].trim() : "";
          if (lineaCierre === "}") i++;

          // ¿Hay else? — soporta "} else {", "else {", "else{"
          const lineaElse = lineas[i] ? lineas[i].trim() : "";
          if (i < lineas.length && (lineaElse.startsWith("} else") || lineaElse.startsWith("else"))) {
            i++; // saltar la línea del else {
            let elseLineas = [];
            while (i < lineas.length && !lineas[i].trim().startsWith("}")) {
              const el = lineas[i].trim();
              if (el && !el.startsWith("//")) elseLineas.push({ texto: el, num: i + 1 });
              i++;
            }

            if (elseLineas.length === 0) {
              errores.push(` + "`" + `else: bloque vacío` + "`" + `);
              filas.push({
                fase: "Cuerpo else",
                clase: "fase-else",
                linea: i,
                lexema: "{ }",
                descripcion: "Bloque de sentencias del else",
                semantica: ` + "`" + `<span class="invalido">✘ El bloque else está vacío</span>` + "`" + `
              });
            } else {
              elseLineas.forEach(el => {
                const asignMatch = el.texto.match(/^([a-zA-Z_]\w*)\s*=\s*(.+)$/);
                let semElse = "";
                if (asignMatch) {
                  const [, varNom, valRaw] = asignMatch;
                  const val = valRaw.trim();
                  if (!tablaSimbolos[varNom]) {
                    errores.push(` + "`" + `else (línea ${el.num}): "${varNom}" no declarada` + "`" + `);
                    semElse = ` + "`" + `<span class="invalido">✘ "${varNom}" no está declarada</span>` + "`" + `;
                  } else {
                    const tipoEsperado = tablaSimbolos[varNom];
                    const tipoVal = inferirTipo(val) || (tablaSimbolos[val] ? tablaSimbolos[val] : null);
                    if (tipoVal && tipoVal !== tipoEsperado) {
                      errores.push(` + "`" + `else (línea ${el.num}): asignación incompatible` + "`" + `);
                      semElse = ` + "`" + `<span class="invalido">✘ tipo incompatible: ${varNom} es ${tipoEsperado}, se asigna ${tipoVal}</span>` + "`" + `;
                    } else {
                      semElse = ` + "`" + `<span class="valido">✔ Asignación válida — ${varNom} : ${tipoEsperado}</span>` + "`" + `;
                    }
                  }
                } else {
                  semElse = ` + "`" + `<span class="valido">✔ Sentencia registrada</span>` + "`" + `;
                }
                filas.push({
                  fase: "Cuerpo else",
                  clase: "fase-else",
                  linea: el.num,
                  lexema: el.texto,
                  descripcion: "Sentencia dentro del else",
                  semantica: semElse
                });
              });
            }
            i++; // saltar }
          }

          continue;
        }

        // Línea no reconocida (no es declaración ni if)
        filas.push({
          fase: "—",
          clase: "",
          linea: i + 1,
          lexema: linea,
          descripcion: "Sentencia no reconocida",
          semantica: ` + "`" + `<span class="advertencia">⚠ No se pudo analizar esta línea</span>` + "`" + `
        });
        i++;
      }

      // ── Tabla de símbolos ─────────────────────────────────────────
      const simEntradas = Object.entries(tablaSimbolos);
      let tablaSimHTML = "";
      if (simEntradas.length > 0) {
        tablaSimHTML = ` + "`" + `
          <h3 style="margin-top:25px;color:#343a40;">Tabla de Símbolos</h3>
          <table>
            <thead><tr><th>Variable</th><th>Tipo</th></tr></thead>
            <tbody>
              ${simEntradas.map(([n,t]) => ` + "`" + `<tr><td class="token">${n}</td><td>${t}</td></tr>` + "`" + `).join("")}
            </tbody>
          </table>` + "`" + `;
      }

      // ── Resumen ───────────────────────────────────────────────────
      const resumenClass = errores.length === 0 ? "ok" : "error";
      const resumenMsg   = errores.length === 0
        ? "✔ Análisis semántico completado sin errores."
        : ` + "`" + `✘ Se encontraron ${errores.length} error(es) semántico(s).` + "`" + `;

      const leyenda = ` + "`" + `
        <div class="leyenda">
          <div class="leyenda-item"><div class="leyenda-color" style="background:#007bff"></div> Declaración</div>
          <div class="leyenda-item"><div class="leyenda-color" style="background:#e83e8c"></div> Condición if</div>
          <div class="leyenda-item"><div class="leyenda-color" style="background:#28a745"></div> Cuerpo if</div>
          <div class="leyenda-item"><div class="leyenda-color" style="background:#6f42c1"></div> Cuerpo else</div>
        </div>` + "`" + `;

      const htmlFilas = filas.map(f => ` + "`" + `
        <tr class="${f.clase}">
          <td>${f.linea}</td>
          <td class="token">${f.lexema}</td>
          <td>${f.fase}</td>
          <td>${f.descripcion}</td>
          <td>${f.semantica}</td>
        </tr>` + "`" + `).join("");

      resultadoDiv.innerHTML = ` + "`" + `
        <div class="resumen ${resumenClass}">${resumenMsg}</div>
        ${leyenda}
        <table>
          <thead>
            <tr>
              <th>Línea</th>
              <th>Lexema</th>
              <th>Fase</th>
              <th>Descripción</th>
              <th>Resultado semántico</th>
            </tr>
          </thead>
          <tbody>${htmlFilas}</tbody>
        </table>
        ${tablaSimHTML}` + "`" + `;
    }
  </script>
</body>
</html>
`

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, page)
	})

	fmt.Println("Servidor corriendo en http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Error al iniciar el servidor:", err)
	}
}
