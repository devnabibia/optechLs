package notify

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type SMS struct { Username, APIKey, BaseURL string }

func SMSFromEnv() *SMS {
	key,user:=os.Getenv("AT_API_KEY"),os.Getenv("AT_USERNAME")
	if key==""||user=="" { return nil }
	base:="https://api.africastalking.com"
	if strings.EqualFold(os.Getenv("AT_ENV"),"sandbox") { base="https://api.sandbox.africastalking.com" }
	return &SMS{Username:user,APIKey:key,BaseURL:base}
}

func (s *SMS) Send(to,message string) error {
	if s==nil { return nil }
	to = normalizeSMSPhone(to)
	form:=url.Values{"username":{s.Username},"to":{to},"message":{message}}
	req,err:=http.NewRequest(http.MethodPost,s.BaseURL+"/version1/messaging",strings.NewReader(form.Encode()))
	if err!=nil{return err}
	req.Header.Set("apiKey",s.APIKey)
	req.Header.Set("Content-Type","application/x-www-form-urlencoded")
	client:=&http.Client{Timeout:15*time.Second}
	resp,err:=client.Do(req);if err!=nil{return err};defer resp.Body.Close()
	var result struct{ SMSMessageData struct{ Recipients []struct{ Status string `json:"status"`; Message string `json:"message"` } `json:"Recipients"` } `json:"SMSMessageData"` }
	if err=json.NewDecoder(resp.Body).Decode(&result);err!=nil{return err}
	if resp.StatusCode<200||resp.StatusCode>=300 { return fmt.Errorf("SMS provider returned HTTP %d",resp.StatusCode) }
	for _,r:=range result.SMSMessageData.Recipients { if !strings.EqualFold(r.Status,"Success") { return fmt.Errorf("SMS delivery failed: %s",r.Message) } }
	log.Printf("Optech SMS request accepted for %s",to)
	return nil
}

func (s *SMS) OrderReceived(name,phone string,id,total int) {
	_ = s.Send(phone,fmt.Sprintf("Hi %s, Optech received order #%d (KES %d). We will update you as it is processed.",name,id,total))
}
func (s *SMS) PaymentConfirmed(phone string,id int,receipt string) {
	_ = s.Send(phone,fmt.Sprintf("Optech: payment confirmed for order #%d. M-Pesa receipt: %s. Thank you.",id,receipt))
}
func (s *SMS) OrderStatus(phone string,id int,status string) {
	_ = s.Send(phone,fmt.Sprintf("Optech update: order #%d is now %s.",id,status))
}

func normalizeSMSPhone(phone string) string {
	var b strings.Builder
	for _,r:=range phone { if r>='0'&&r<='9' { b.WriteRune(r) } }
	p:=b.String()
	if strings.HasPrefix(p,"0")&&len(p)==10 { return "+254"+p[1:] }
	if (strings.HasPrefix(p,"7")||strings.HasPrefix(p,"1"))&&len(p)==9 { return "+254"+p }
	if strings.HasPrefix(p,"254")&&len(p)==12 { return "+"+p }
	return phone
}
