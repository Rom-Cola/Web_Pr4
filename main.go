package main

import (
	"fmt"
	"html/template"
	"math"
	"net/http"
	"strconv"
)

type SCResults struct {
	HasTask1 bool
	Task1    Task1Data
	HasTask2 bool
	Task2    Task2Data
	HasTask3 bool
	Task3    Task3Data
}

type Task1Data struct {
	Im, Impa, Sek, Smin float64
}

type Task2Data struct {
	Xc, Xt, Xsum, Ip0 float64
}

type Task3Data struct {
	Xt, Kpr                            float64
	I3N110, I2N110, I3Min110, I2Min110 float64
	I3N10, I2N10, I3Min10, I2Min10     float64
}

const htmlTemplate = `
<!DOCTYPE html>
<html lang="uk">
<head>
    <meta charset="UTF-8">
    <title>Електромережі | ПР4</title>
    <style>
        :root {
            --primary: #4f46e5;
            --bg: #f8fafc;
            --card-bg: #ffffff;
            --text: #1e293b;
            --accent: #6366f1;
        }
        body { font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; background-color: var(--bg); color: var(--text); line-height: 1.6; margin: 0; padding: 20px; }
        .container { max-width: 1000px; margin: 0 auto; }
        .card { background: var(--card-bg); padding: 30px; border-radius: 12px; box-shadow: 0 4px 6px -1px rgba(0,0,0,0.1); margin-bottom: 30px; }
        h1 { text-align: center; color: var(--primary); margin-bottom: 40px; }
        h2 { border-bottom: 2px solid var(--bg); padding-bottom: 10px; color: var(--primary); margin-top: 0; }
        h3 { font-size: 1.1rem; color: #64748b; margin-top: 20px; }
        .grid-form { display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 15px; margin-bottom: 20px; }
        .input-group { display: flex; flex-direction: column; }
        label { font-size: 0.85rem; font-weight: 600; margin-bottom: 5px; }
        input { padding: 8px 12px; border: 1px solid #cbd5e1; border-radius: 6px; font-size: 0.95rem; }
        button { background: var(--primary); color: white; border: none; padding: 12px; border-radius: 6px; cursor: pointer; font-weight: bold; transition: background 0.3s; width: 100%; margin-top: 10px; }
        button:hover { background: var(--accent); }
        .result-box { background: #f1f5f9; padding: 20px; border-radius: 8px; border-left: 5px solid var(--primary); margin-top: 20px; }
        .res-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; font-size: 0.95rem; }
        .val { font-weight: bold; color: var(--primary); }
        hr { border: 0; height: 1px; background: #e2e8f0; margin: 30px 0; }
    </style>
</head>
<body>
    <div class="container">
        <h1>Аналіз струмів КЗ та вибір провідників</h1>

        <!-- Task 1 -->
        <div class="card">
            <h2>1. Вибір та перевірка кабелів 10 кВ</h2>
            <form method="POST" action="/task1">
                <div class="grid-form">
                    <div class="input-group"><label>Струм КЗ Iₖ (кА)</label><input type="number" step="any" name="ik" value="2.5"></div>
                    <div class="input-group"><label>Час вимкнення t_ф (с)</label><input type="number" step="any" name="tf" value="2.5"></div>
                    <div class="input-group"><label>Потужність ТП Sₘ (кВА)</label><input type="number" step="any" name="sm" value="1300"></div>
                    <div class="input-group"><label>Екон. густина j_ек</label><input type="number" step="any" name="jek" value="1.4"></div>
                    <div class="input-group"><label>Коефіцієнт Cₜ</label><input type="number" step="any" name="ct" value="92"></div>
                </div>
                <button type="submit">Розрахувати переріз</button>
            </form>
            {{if .HasTask1}}
            <div class="result-box">
                <div class="res-grid">
                    <span>Струм (норм. режим):</span> <span class="val">{{printf "%.1f" .Task1.Im}} А</span>
                    <span>Струм (післяавар. режим):</span> <span class="val">{{printf "%.1f" .Task1.Impa}} А</span>
                    <span>Економічний переріз S_ек:</span> <span class="val">{{printf "%.1f" .Task1.Sek}} мм²</span>
                    <span>Термічна стійкість S_min:</span> <span class="val">{{printf "%.1f" .Task1.Smin}} мм²</span>
                </div>
            </div>
            {{end}}
        </div>

        <!-- Task 2 -->
        <div class="card">
            <h2>2. Струми КЗ на шинах 10 кВ ГПП</h2>
            <form method="POST" action="/task2">
                <div class="grid-form">
                    <div class="input-group"><label>Потужність КЗ Sₖ (МВА)</label><input type="number" step="any" name="sk" value="200"></div>
                    <div class="input-group"><label>Напруга U_с.н (кВ)</label><input type="number" step="any" name="uch" value="10.5"></div>
                    <div class="input-group"><label>Ном. потужність S_ном.т</label><input type="number" step="any" name="snomt" value="6.3"></div>
                    <div class="input-group"><label>Напруга КЗ Uₖ (%)</label><input type="number" step="any" name="uk" value="10.5"></div>
                </div>
                <button type="submit">Розрахувати реактанси</button>
            </form>
            {{if .HasTask2}}
            <div class="result-box">
                <div class="res-grid">
                    <span>Опір системи X꜀:</span> <span class="val">{{printf "%.2f" .Task2.Xc}} Ом</span>
                    <span>Опір трансформатора Xₜ:</span> <span class="val">{{printf "%.2f" .Task2.Xt}} Ом</span>
                    <span>Сумарний опір X_Σ:</span> <span class="val">{{printf "%.2f" .Task2.Xsum}} Ом</span>
                    <span>Струм трифазного КЗ I_П0:</span> <span class="val">{{printf "%.2f" .Task2.Ip0}} кА</span>
                </div>
            </div>
            {{end}}
        </div>

        <!-- Task 3 -->
        <div class="card">
            <h2>3. Струми КЗ для підстанції 110/10 кВ</h2>
            <form method="POST" action="/task3">
                <div class="grid-form">
                    <div class="input-group"><label>Напруга ВН (кВ)</label><input type="number" step="any" name="uvn" value="115"></div>
                    <div class="input-group"><label>Напруга НН (кВ)</label><input type="number" step="any" name="unn" value="11"></div>
                    <div class="input-group"><label>S_ном.т (МВА)</label><input type="number" step="any" name="snomt3" value="6.3"></div>
                    <div class="input-group"><label>U_k.max (%)</label><input type="number" step="any" name="ukmax" value="11.1"></div>
                </div>
                <button type="submit">Комплексний аналіз режимів</button>
            </form>
            {{if .HasTask3}}
            <div class="result-box">
                <h3>Шини 110 кВ (Опір трансформатора: {{printf "%.0f" .Task3.Xt}} Ом)</h3>
                <div class="res-grid">
                    <span>Нормальний: I(3) = <span class="val">{{printf "%.0f" .Task3.I3N110}} А</span></span>
                    <span>I(2) = <span class="val">{{printf "%.0f" .Task3.I2N110}} А</span></span>
                    <span>Мінімальний: I(3) = <span class="val">{{printf "%.0f" .Task3.I3Min110}} А</span></span>
                    <span>I(2) = <span class="val">{{printf "%.0f" .Task3.I2Min110}} А</span></span>
                </div>
                <hr>
                <h3>Шини 10 кВ (Коеф. приведення: {{printf "%.3f" .Task3.Kpr}})</h3>
                <div class="res-grid">
                    <span>Нормальний: I(3) = <span class="val">{{printf "%.0f" .Task3.I3N10}} А</span></span>
                    <span>I(2) = <span class="val">{{printf "%.0f" .Task3.I2N10}} А</span></span>
                    <span>Мінімальний: I(3) = <span class="val">{{printf "%.0f" .Task3.I3Min10}} А</span></span>
                    <span>I(2) = <span class="val">{{printf "%.0f" .Task3.I2Min10}} А</span></span>
                </div>
            </div>
            {{end}}
        </div>
    </div>
</body>
</html>
`

func getF(r *http.Request, key string) float64 {
	val, _ := strconv.ParseFloat(r.FormValue(key), 64)
	return val
}

func mainHandler(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.New("main").Parse(htmlTemplate))
	tmpl.Execute(w, SCResults{})
}

func task1(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	ik, tf, sm, jek, ct := getF(r, "ik"), getF(r, "tf"), getF(r, "sm"), getF(r, "jek"), getF(r, "ct")
	im := (sm / 2) / (math.Sqrt(3) * 10)
	data := Task1Data{
		Im:   im,
		Impa: 2 * im,
		Sek:  im / jek,
		Smin: (ik * 1000 * math.Sqrt(tf)) / ct,
	}
	template.Must(template.New("main").Parse(htmlTemplate)).Execute(w, SCResults{HasTask1: true, Task1: data})
}

func task2(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	sk, uch, snomt, uk := getF(r, "sk"), getF(r, "uch"), getF(r, "snomt"), getF(r, "uk")
	xc := (uch * uch) / sk
	xt := (uk / 100) * (uch * uch) / snomt
	data := Task2Data{Xc: xc, Xt: xt, Xsum: xc + xt, Ip0: uch / (math.Sqrt(3) * (xc + xt))}
	template.Must(template.New("main").Parse(htmlTemplate)).Execute(w, SCResults{HasTask2: true, Task2: data})
}

func task3(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	uvn, unn, snomt, ukmax := getF(r, "uvn"), getF(r, "unn"), getF(r, "snomt3"), getF(r, "ukmax")
	xt := (ukmax * uvn * uvn) / (100 * snomt)
	kpr := (unn * unn) / (uvn * uvn)

	// Розрахунок за константами з прикладу
	calcMode := func(r_c, x_c, volt float64) (float64, float64) {
		z := math.Sqrt(r_c*r_c + (x_c+xt)*(x_c+xt))
		i3 := (volt * 1000) / (math.Sqrt(3) * z)
		return i3, i3 * (math.Sqrt(3) / 2)
	}

	i3n, i2n := calcMode(10.65, 24.02, uvn)
	i3m, i2m := calcMode(34.88, 65.68, uvn)
	i3n10, i2n10 := calcMode(10.65*kpr, 24.02*kpr, unn)
	i3m10, i2m10 := calcMode(34.88*kpr, 65.68*kpr, unn)

	data := Task3Data{
		Xt: xt, Kpr: kpr,
		I3N110: i3n, I2N110: i2n, I3Min110: i3m, I2Min110: i2m,
		I3N10: i3n10, I2N10: i2n10, I3Min10: i3m10, I2Min10: i2m10,
	}
	template.Must(template.New("main").Parse(htmlTemplate)).Execute(w, SCResults{HasTask3: true, Task3: data})
}

func main() {
	http.HandleFunc("/", mainHandler)
	http.HandleFunc("/task1", task1)
	http.HandleFunc("/task2", task2)
	http.HandleFunc("/task3", task3)
	fmt.Println("Power System SC Calculator running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
