package payment

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

type Client struct {
	BaseURL, ConsumerKey, ConsumerSecret, ShortCode, Passkey, CallbackURL, AccountName string
	HTTP *http.Client
}

func FromEnv() *Client {
	key, secret := os.Getenv("MPESA_CONSUMER_KEY"), os.Getenv("MPESA_CONSUMER_SECRET")
	short, pass, callback := os.Getenv("MPESA_SHORTCODE"), os.Getenv("MPESA_PASSKEY"), os.Getenv("MPESA_CALLBACK_URL")
	if key=="" || secret=="" || short=="" || pass=="" || callback=="" { return nil }
	base:=strings.TrimRight(os.Getenv("MPESA_BASE_URL"),"/")
	if base=="" { base="https://sandbox.safaricom.co.ke" }
	return &Client{BaseURL:base,ConsumerKey:key,ConsumerSecret:secret,ShortCode:short,Passkey:pass,CallbackURL:callback,AccountName:"Optech",HTTP:&http.Client{Timeout:20*time.Second}}
}

type STKResult struct { MerchantRequestID string `json:"MerchantRequestID"`; CheckoutRequestID string `json:"CheckoutRequestID"`; CustomerMessage string `json:"CustomerMessage"` }

func normalizePhone(phone string)(string,error) {
	var digits strings.Builder
	for _,r:=range phone { if r>='0'&&r<='9' { digits.WriteRune(r) } }
	p:=digits.String()
	switch { case strings.HasPrefix(p,"0")&&len(p)==10: p="254"+p[1:]
	case strings.HasPrefix(p,"7")&&len(p)==9: p="254"+p
	case strings.HasPrefix(p,"1")&&len(p)==9: p="254"+p
	case strings.HasPrefix(p,"254")&&len(p)==12:
	default: return "",errors.New("enter a valid Kenyan M-Pesa phone number") }
	return p,nil
}

func (c *Client) token(ctx context.Context)(string,error) {
	req,err:=http.NewRequestWithContext(ctx,http.MethodGet,c.BaseURL+"/oauth/v1/generate?grant_type=client_credentials",nil)
	if err!=nil{return "",err}
	req.SetBasicAuth(c.ConsumerKey,c.ConsumerSecret)
	resp,err:=c.http().Do(req);if err!=nil{return "",err};defer resp.Body.Close()
	var out struct{ AccessToken string `json:"access_token"`; Error string `json:"errorMessage"` }
	if err=json.NewDecoder(resp.Body).Decode(&out);err!=nil{return "",err}
	if resp.StatusCode<200||resp.StatusCode>=300||out.AccessToken=="" {return "",fmt.Errorf("Daraja token request failed: %s",out.Error)}
	return out.AccessToken,nil
}

func (c *Client) http()*http.Client { if c.HTTP!=nil{return c.HTTP};return &http.Client{Timeout:20*time.Second} }

func (c *Client) STKPush(ctx context.Context, phone string, amount int, orderID int)(STKResult,error) {
	var empty STKResult
	if amount<1{return empty,errors.New("payment amount must be positive")}
	p,err:=normalizePhone(phone);if err!=nil{return empty,err}
	token,err:=c.token(ctx);if err!=nil{return empty,err}
	timestamp:=time.Now().Format("20060102150405")
	password:=base64.StdEncoding.EncodeToString([]byte(c.ShortCode+c.Passkey+timestamp))
	body:=map[string]any{"BusinessShortCode":c.ShortCode,"Password":password,"Timestamp":timestamp,"TransactionType":"CustomerPayBillOnline","Amount":amount,"PartyA":p,"PartyB":c.ShortCode,"PhoneNumber":p,"CallBackURL":c.CallbackURL,"AccountReference":fmt.Sprintf("OPTECH%d",orderID),"TransactionDesc":fmt.Sprintf("Optech order %d",orderID)}
	raw,_:=json.Marshal(body)
	req,err:=http.NewRequestWithContext(ctx,http.MethodPost,c.BaseURL+"/mpesa/stkpush/v1/processrequest",bytes.NewReader(raw));if err!=nil{return empty,err}
	req.Header.Set("Authorization","Bearer "+token);req.Header.Set("Content-Type","application/json")
	resp,err:=c.http().Do(req);if err!=nil{return empty,err};defer resp.Body.Close()
	var out STKResult
	var failure struct{ ResponseDescription string `json:"ResponseDescription"`; ErrorMessage string `json:"errorMessage"` }
	dec:=json.NewDecoder(resp.Body)
	if resp.StatusCode<200||resp.StatusCode>=300 { _=dec.Decode(&failure);return empty,fmt.Errorf("Daraja STK request failed: %s",first(failure.ResponseDescription,failure.ErrorMessage)) }
	if err=dec.Decode(&out);err!=nil{return empty,err}
	if out.CheckoutRequestID=="" {return empty,errors.New("Daraja did not return a checkout request ID")}
	return out,nil
}

func first(a,b string)string{if a!=""{return a};return b}
var _ = strconv.Itoa
