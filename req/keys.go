package req

import "github.com/open4go/req5rsp/cst"

// Keys 密钥管理
type Keys struct {
	// Name 密钥名称(例如：微信支付商户)
	Name string `form:"name" json:"name" xml:"name"  binding:"required"`
	// Private 密钥
	Private string `form:"private" json:"private" xml:"private"`
	// Type 密钥类型
	Type string `form:"type" json:"type" xml:"type"  binding:"required"`
	// MerchantConf 微信/支付宝/银行商户块。拉卡拉（type=3）允许为空，必填改在 finance-api create。
	MerchantConf *Merchant `form:"merchant_conf" json:"merchant_conf" xml:"merchant_conf"`
	// Lakala 拉卡拉网关密钥。type=3 时由 finance-api 校验大陆开放平台 v3 或原日本拉卡拉必填项。
	Lakala Lakala `form:"lakala" json:"lakala" xml:"lakala"`
	// 支付单位
	Unit cst.PayUnit `form:"unit" json:"unit" xml:"unit"`
	// Enabled 是否启用
	Enabled bool `form:"enabled" json:"enabled" xml:"enabled"`
}

// Lakala 拉卡拉网关密钥。支持大陆开放平台 v3（o.lakala.com，LKLAPI-SHA256withRSA）及兼容原日本拉卡拉（pay.lakala-japan.com）。
type Lakala struct {
	// 大陆拉卡拉开放平台 v3 参数（o.lakala.com）
	AppID        string `form:"app_id" json:"app_id" xml:"app_id"`
	SerialNo     string `form:"serial_no" json:"serial_no" xml:"serial_no"`
	MerchantNo   string `form:"merchant_no" json:"merchant_no" xml:"merchant_no"`
	TermNo       string `form:"term_no" json:"term_no" xml:"term_no"`
	OrgCode      string `form:"org_code" json:"org_code" xml:"org_code"`
	PrivateKey   string `form:"private_key" json:"private_key" xml:"private_key"`
	PlatformCert string `form:"platform_cert" json:"platform_cert" xml:"platform_cert"`
	AccountType  string `form:"account_type" json:"account_type" xml:"account_type"`
	TransType    string `form:"trans_type" json:"trans_type" xml:"trans_type"`
	RequestIP    string `form:"request_ip" json:"request_ip" xml:"request_ip"`

	// 通用配置
	Env       string `form:"env" json:"env" xml:"env"` // test | prod
	NotifyURL string `form:"notify_url" json:"notify_url" xml:"notify_url"`
	Redirect  string `form:"redirect" json:"redirect" xml:"redirect"`
	Currency  string `form:"currency" json:"currency" xml:"currency"` // 空则 CNY
	Version   string `form:"version" json:"version" xml:"version"`

	// 兼容原日本拉卡拉（pay.lakala-japan.com）
	PartnerCode    string `form:"partner_code" json:"partner_code" xml:"partner_code"`
	CredentialCode string `form:"credential_code" json:"credential_code" xml:"credential_code"`
}

type Merchant struct {
	// 商户id
	MerchantID string `form:"merchant_id" json:"merchant_id" xml:"merchant_id"`
	// 商户证书序列号
	MerchantCertSN string `form:"merchant_cert_sn" json:"merchant_cert_sn" xml:"merchant_cert_sn"`
	// 商户 APIv3 密钥（微信支付），不是小程序 AppSecret
	MerchantAPIKey string `form:"merchant_api_key" json:"merchant_api_key" xml:"merchant_api_key"`
	// 小程序 AppSecret，服务端换 token / 用户身份
	AppSecret string `form:"app_secret" json:"app_secret" xml:"app_secret"`
	// Secret 与 app_secret 同义，兼容只传 secret 的客户端
	Secret string `form:"secret" json:"secret" xml:"secret"`
	// 应用Id
	AppID string `form:"app_id" json:"app_id" xml:"app_id"`
	// 回调地址
	Callback string `form:"callback" json:"callback" xml:"callback"`
}
