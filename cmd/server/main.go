package main

import (
 "encoding/json"
 "log"
 "net/http"
 "github.com/kholipha-ahmmad-al-amin/go-supplier-evidence-hashchain-platform/internal/ledger"
)
type evidenceInput struct { ID string `json:"id"`; SupplierID string `json:"supplier_id"`; EvidenceType string `json:"evidence_type"`; Body string `json:"body"` }
func main() { store:=ledger.New();mux:=http.NewServeMux();mux.HandleFunc("/health",func(w http.ResponseWriter,r *http.Request){json.NewEncoder(w).Encode(map[string]string{"status":"ok"})});mux.HandleFunc("/evidence",func(w http.ResponseWriter,r *http.Request){if r.Method!="POST"{http.Error(w,"method not allowed",405);return};var input evidenceInput;if json.NewDecoder(r.Body).Decode(&input)!=nil{http.Error(w,"invalid JSON",400);return};entry,err:=store.Append(r.Header.Get("X-Role"),input.ID,input.SupplierID,input.EvidenceType,input.Body);if err!=nil{http.Error(w,err.Error(),status(err));return};json.NewEncoder(w).Encode(entry)});mux.HandleFunc("/verify",func(w http.ResponseWriter,r *http.Request){if err:=store.Verify(r.Header.Get("X-Role"));err!=nil{http.Error(w,err.Error(),status(err));return};json.NewEncoder(w).Encode(map[string]string{"status":"valid"})});log.Fatal(http.ListenAndServe("0.0.0.0:16200",mux)) }
func status(err error) int { if len(err.Error())>=9&&err.Error()[:9]=="FORBIDDEN"{return 403};if len(err.Error())>=8&&err.Error()[:8]=="CONFLICT"{return 409};if len(err.Error())>=9&&err.Error()[:9]=="NOT_FOUND"{return 404};return 400 }

