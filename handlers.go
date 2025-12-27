package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
)

type LengthUnit int

type Metric struct {
	name string
	coef float64
}

type TempMetric struct {
	name    string
	formula func(float64) float64
}

const (
	Centimeter LengthUnit = iota + 1
	Meter
	Kilometer
	Inches
	Feet
	Miles
)

var MetricToLengthUnit = map[LengthUnit]Metric{
	Centimeter: Metric{name: "cm.", coef: 0.01},
	Meter:      Metric{name: "m.", coef: 1.0},
	Kilometer:  Metric{name: "km.", coef: 1000.0},
	Inches:     Metric{name: "inch.", coef: 0.0254},
	Feet:       Metric{name: "ft.", coef: 0.3048},
	Miles:      Metric{name: "mile.", coef: 1852.0},
}

type WeightUnit int

const (
	Gramm WeightUnit = iota + 1
	Killogramm
	Tons
	Pounds
	Ounces
)

var MetricToWeightUnit = map[WeightUnit]Metric{
	Gramm:      Metric{name: "g.", coef: 1.0},
	Killogramm: Metric{name: "kg.", coef: 1_000.0},
	Tons:       Metric{name: "tons", coef: 1_000_000.0},
	Pounds:     Metric{name: "pound", coef: 453.592},
	Ounces:     Metric{name: "ounces", coef: 28.3495},
}

type TempUnit int

const (
	Celsius TempUnit = iota + 1
	Fahrenheit
)

var TempUnitToMetric = map[TempUnit]TempMetric{
	Celsius: TempMetric{name: "C.", formula: func(c float64) float64 {
		return (c * 9 / 5) + 32
	}},
	Fahrenheit: TempMetric{name: "F. ", formula: func(f float64) float64 {
		return (f - 32) * 5 / 9
	}},
}

type Output struct {
	NameFrom string
	NameTo   string
	Input    float64
	Output   float64
}

func handleRoot(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		log.Fatal(err)
	}
	tmpl.Execute(w, nil)
}

func handleLength(w http.ResponseWriter, r *http.Request) {
	htmlStr := (`

					<form id="data-form" hx-post="/length/submit/" hx-swap="innerHTML">
                     <div class="mb-3">
                        <label for="textField1" class="form-label">Enter the length to Convert</label>
                        <input type="text" class="form-control" name="units" id="textField1" aria-describedby="emailHelp">
                    </div>
                    <div class="mb-3">
                        <label for="selectField1" class="form-label">Enter the metric to Convert from</label>
                        <select class="form-select" id="selectField1" name="from" aria-label="Default select example">
                          <option value="1">cm.</option>
                          <option value="2">m.</option>
                          <option value="3">km.</option>
                          <option value="4">inches</option>
                          <option value="5">feet</option>
                          <option value="6">miles</option>
                        </select>
                    </div>
                    <div class="mb-3">
                        <label for="selectField2" class="form-label">Enter the metric to Convert to</label>
                        <select class="form-select" id="selectField2" name="to" aria-label="Default select example">
                          <option value="1">cm.</option>
                          <option value="2">m.</option>
                          <option value="3">km.</option>
                          <option value="4">inches</option>
                          <option value="5">feet</option>
                          <option value="6">miles</option>
                        </select>
                    </div>
                      <button type="submit" class="btn btn-primary">Submit</button>
                    </form>

	`)
	tmpl, _ := template.New("t").Parse(htmlStr)
	tmpl.Execute(w, nil)
}

func handleWeight(w http.ResponseWriter, r *http.Request) {

	htmlStr := (`

                    <form id="data-form" hx-post="/weight/submit/" hx-swap="innerHTML">
                     <div class="mb-3">
                        <label for="textField1" class="form-label">Enter the weight to Convert</label>
                        <input type="text" class="form-control" id="textField1" name="units">
                    </div>
                    <div class="mb-3">
                        <label for="selectField1" class="form-label">Enter the metric to Convert from</label>
                        <select class="form-select" id="selectField1" aria-label="Default select example" name="from">
                          <option value="1">g.</option>
                          <option value="2">kg.</option>
                          <option value="3">tons</option>
                          <option value="4">pounds</option>
                          <option value="5">ounces</option>
                        </select>
                    </div>
                    <div class="mb-3">
                        <label for="selectField2" class="form-label">Enter the metric to Convert to</label>
                        <select class="form-select" id="selectField2" aria-label="Default select example" name="to">
                          <option value="1">g.</option>
                          <option value="2">kg.</option>
                          <option value="3">tons</option>
                          <option value="4">pounds</option>
                          <option value="5">ounces</option>
                        </select>
                    </div>
                      <button type="submit" class="btn btn-primary">Submit</button>
                    </form>
	`)
	tmpl, _ := template.New("t").Parse(htmlStr)
	tmpl.Execute(w, nil)
}

func handleTemparature(w http.ResponseWriter, r *http.Request) {
	htmlStr := `
                    <form id="data-form" hx-post="/temparature/submit/" hx-swap="innerHTML">
                     <div class="mb-3">
                        <label for="textField1" class="form-label">Enter the temparature to Convert</label>
                        <input type="text" class="form-control" id="textField1" name="units">
                    </div>
                    <div class="mb-3">
                        <label for="selectField1" class="form-label">Enter the metric to Convert from</label>
                        <select class="form-select" id="selectField1" aria-label="Default select example" name="from">
                          <option value="1">C.</option>
                          <option value="2">F.</option>
                        </select>
                    </div>
                    <div class="mb-3">
                        <label for="selectField2" class="form-label">Enter the metric to Convert to</label>
                        <select class="form-select" id="selectField2" aria-label="Default select example" name="to">
                          <option value="1">C.</option>
                          <option value="2">F.</option>
                        </select>
                    </div>
                      <button type="submit" class="btn btn-primary">Submit</button>
                    </form>
	`
	tmpl, _ := template.New("t").Parse(htmlStr)
	tmpl.Execute(w, nil)
}

func handleLengthSubmit(w http.ResponseWriter, r *http.Request) {
	units, err := strconv.Atoi(r.PostFormValue("units"))
	if err != nil {
		w.Write([]byte("invalid input\n"))
	}
	unitsFloat := float64(units)

	from, err := strconv.Atoi(r.PostFormValue("from"))
	if err != nil {
		w.Write([]byte("invalid input\n"))
	}
	lengthUnitFrom := LengthUnit(from)

	to, err := strconv.Atoi(r.PostFormValue("to"))
	if err != nil {
		w.Write([]byte("invalid input\n"))
	}
	lengthUnitTo := LengthUnit(to)

	nameUnitFrom := MetricToLengthUnit[lengthUnitFrom].name
	nameUnitTo := MetricToLengthUnit[lengthUnitTo].name

	converted := MetricToLengthUnit[lengthUnitFrom].coef / MetricToLengthUnit[lengthUnitTo].coef * unitsFloat

	result := Output{
		NameTo:   nameUnitTo,
		NameFrom: nameUnitFrom,
		Input:    unitsFloat,
		Output:   converted,
	}

	htmlStr := `
        <div class="row mt-3">
			<h1 class="lead"><b>Result of your calculation:</b></h1>
			<h1 class="lead">{{.Input}} {{.NameFrom}} = {{.Output}} {{.NameTo}}</h1>
        </div>
	`

	tmpl, err := template.New("t").Parse(htmlStr)
	if err != nil {
		fmt.Println(err)
	}
	tmpl.Execute(w, result)

}

func handleWeightSubmit(w http.ResponseWriter, r *http.Request) {

	units, err := strconv.Atoi(r.PostFormValue("units"))
	if err != nil {
		w.Write([]byte("invalid input\n"))
	}
	unitsFloat := float64(units)

	from, err := strconv.Atoi(r.PostFormValue("from"))
	if err != nil {
		w.Write([]byte("invalid input\n"))
	}
	weightUnitFrom := WeightUnit(from)

	to, err := strconv.Atoi(r.PostFormValue("to"))
	if err != nil {
		w.Write([]byte("invalid input\n"))
	}
	weightUnitTo := WeightUnit(to)

	nameUnitFrom := MetricToWeightUnit[weightUnitFrom].name
	nameUnitTo := MetricToWeightUnit[weightUnitTo].name

	converted := MetricToWeightUnit[weightUnitFrom].coef / MetricToWeightUnit[weightUnitTo].coef * unitsFloat

	result := Output{
		NameTo:   nameUnitTo,
		NameFrom: nameUnitFrom,
		Input:    unitsFloat,
		Output:   converted,
	}

	htmlStr := `
        <div class="row mt-3">
			<h1 class="lead"><b>Result of your calculation:</b></h1>
			<h1 class="lead">{{.Input}} {{.NameFrom}} = {{.Output}} {{.NameTo}}</h1>
        </div>
	`

	tmpl, err := template.New("t").Parse(htmlStr)
	if err != nil {
		fmt.Println(err)
	}
	tmpl.Execute(w, result)
}

func handleTempSubmit(w http.ResponseWriter, r *http.Request) {
	units, err := strconv.Atoi(r.PostFormValue("units"))
	if err != nil {
		w.Write([]byte("invalid input\n"))
	}
	unitsFloat := float64(units)

	from, err := strconv.Atoi(r.PostFormValue("from"))
	if err != nil {
		w.Write([]byte("invalid input\n"))
	}
	tempUnitFrom := TempUnit(from)

	to, err := strconv.Atoi(r.PostFormValue("to"))
	if err != nil {
		w.Write([]byte("invalid input\n"))
	}
	tempUnitTo := TempUnit(to)

	var result = new(Output)

	metricFrom := TempUnitToMetric[tempUnitFrom]
	metricTo := TempUnitToMetric[tempUnitTo]

	result.NameFrom = metricFrom.name
	result.NameTo = metricTo.name
	fmt.Println(unitsFloat)
	if tempUnitTo == tempUnitFrom {
		result.Input = unitsFloat
		result.Output = unitsFloat
		goto execution
	}

	switch tempUnitFrom {
	case Celsius:
		result.Input = unitsFloat
		result.Output = metricFrom.formula(unitsFloat)
	case Fahrenheit:
		result.Input = unitsFloat
		result.Output = metricFrom.formula(unitsFloat)
	}

execution:
	htmlStr := `
        <div class="row mt-3">
			<h1 class="lead"><b>Result of your calculation:</b></h1>
			<h1 class="lead">{{.Input}} {{.NameFrom}} = {{.Output}} {{.NameTo}}</h1>
        </div>
	`

	tmpl, err := template.New("t").Parse(htmlStr)
	if err != nil {
		fmt.Println(err)
	}
	tmpl.Execute(w, result)
}
