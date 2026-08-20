package ledger

import (
 "crypto/sha256"
 "encoding/hex"
 "errors"
 "fmt"
 "sync"
 "time"
)

type Entry struct { ID string `json:"id"`; SupplierID string `json:"supplier_id"`; EvidenceType string `json:"evidence_type"`; Body string `json:"body"`; PreviousHash string `json:"previous_hash"`; Hash string `json:"hash"`; RecordedAt time.Time `json:"recorded_at"` }
type Ledger struct { mu sync.RWMutex; entries []Entry; ids map[string]bool; audits []string }
func New() *Ledger { return &Ledger{ids: map[string]bool{}} }
func digest(previous, id, supplier, evidenceType, body string) string { value := fmt.Sprintf("%s|%s|%s|%s|%s",previous,id,supplier,evidenceType,body); sum:=sha256.Sum256([]byte(value)); return hex.EncodeToString(sum[:]) }
func (l *Ledger) Append(role, id, supplierID, evidenceType, body string) (Entry,error) { l.mu.Lock();defer l.mu.Unlock();if role!="compliance-recorder" { return Entry{},errors.New("FORBIDDEN: compliance-recorder role is required") };if len(id)<5||len(supplierID)<5||evidenceType==""||len(body)<10 { return Entry{},errors.New("VALIDATION: evidence identifiers, type, and body are required") };if l.ids[id] { return Entry{},errors.New("CONFLICT: evidence ID already exists") };previous:="";if len(l.entries)>0 { previous=l.entries[len(l.entries)-1].Hash };entry:=Entry{ID:id,SupplierID:supplierID,EvidenceType:evidenceType,Body:body,PreviousHash:previous,Hash:digest(previous,id,supplierID,evidenceType,body),RecordedAt:time.Now().UTC()};l.entries=append(l.entries,entry);l.ids[id]=true;l.audits=append(l.audits,"evidence.appended");return entry,nil }
func (l *Ledger) Verify(role string) error { l.mu.RLock();defer l.mu.RUnlock();if role!="evidence-auditor" { return errors.New("FORBIDDEN: evidence-auditor role is required") };previous:="";for _,entry:=range l.entries { if entry.PreviousHash!=previous||entry.Hash!=digest(previous,entry.ID,entry.SupplierID,entry.EvidenceType,entry.Body) { return errors.New("INTEGRITY_FAILURE: evidence hash chain is invalid") };previous=entry.Hash };return nil }
func (l *Ledger) Get(id string) (Entry,error) { l.mu.RLock();defer l.mu.RUnlock();for _,entry:=range l.entries { if entry.ID==id{return entry,nil} };return Entry{},errors.New("NOT_FOUND: evidence was not found") }
func (l *Ledger) Snapshot() []Entry { l.mu.RLock();defer l.mu.RUnlock();copyEntries:=make([]Entry,len(l.entries));copy(copyEntries,l.entries);return copyEntries }
