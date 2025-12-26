package main

import (
	"html/template"
	"log"
	"net/http"
)

func handleRoot(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		log.Fatal(err)
	}
	tmpl.Execute(w, nil)
}

func handleLength(w http.ResponseWriter, r *http.Request) {
	htmlStr := (`

                    <form id="data-form">
                     <div class="mb-3">
                        <label for="textField1" class="form-label">Enter the length to Convert</label>
                        <input type="text" class="form-control" id="textField1" aria-describedby="emailHelp">
                    </div>
                    <div class="mb-3">
                        <label for="selectField1" class="form-label">Enter the length to Convert from</label>
                        <select class="form-select" id="selectField1" aria-label="Default select example">
                          <option value="1">cm.</option>
                          <option value="2">m.</option>
                          <option value="3">km.</option>
                          <option value="4">inches</option>
                          <option value="5">feet</option>
                          <option value="6">miles</option>
                        </select>
                    </div>
                    <div class="mb-3">
                        <label for="selectField2" class="form-label">Enter the length to Convert to</label>
                        <select class="form-select" id="selectField2" aria-label="Default select example">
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

                    <form id="data-form">
                     <div class="mb-3">
                        <label for="textField1" class="form-label">Enter the length to Convert</label>
                        <input type="text" class="form-control" id="textField1" aria-describedby="emailHelp">
                    </div>
                    <div class="mb-3">
                        <label for="selectField1" class="form-label">Enter the length to Convert from</label>
                        <select class="form-select" id="selectField1" aria-label="Default select example">
                          <option value="1">g.</option>
                          <option value="2">kg.</option>
                          <option value="3">tons</option>
                          <option value="4">pounds</option>
                          <option value="5">ounces</option>
                          <option value="6">tons</option>
                        </select>
                    </div>
                    <div class="mb-3">
                        <label for="selectField2" class="form-label">Enter the length to Convert to</label>
                        <select class="form-select" id="selectField2" aria-label="Default select example">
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
	
                    <form id="data-form">
                     <div class="mb-3">
                        <label for="textField1" class="form-label">Enter the length to Convert</label>
                        <input type="text" class="form-control" id="textField1" aria-describedby="emailHelp">
                    </div>
                    <div class="mb-3">
                        <label for="selectField1" class="form-label">Enter the length to Convert from</label>
                        <select class="form-select" id="selectField1" aria-label="Default select example">
                          <option value="1">C.</option>
                          <option value="2">F.</option>
                        </select>
                    </div>
                    <div class="mb-3">
                        <label for="selectField2" class="form-label">Enter the length to Convert to</label>
                        <select class="form-select" id="selectField2" aria-label="Default select example">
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
