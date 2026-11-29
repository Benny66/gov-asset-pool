package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"gov-asset-pool/database"
	"gov-asset-pool/models"
)

// 资产编码规则：全局单条配置，存储复用既有字典表（不新建表、不新增模型）。
// 字典类型 asset_no_rule 下只放一条 item：Value=模板字符串，Remark=参数 JSON。
// 默认值的单一真相在 database 包（services 已依赖 database，反向依赖会成环）。
//
// 取号策略：按规则渲染出的编码形态构造正则，从同范围历史 asset_no 中精确提取
// 流水号取最大值；最终写入靠 assets.asset_no 唯一索引兜底，冲突时重试。
// 这样避免用 SQL LIKE 匹配模板字面（下划线等字符是 LIKE 通配符，易误匹配）。

const AssetNoRuleDictCode = database.AssetNoRuleDictCode

const assetNoMaxLength = 64 // models.Asset.AssetNo size:64

var (
	ErrAssetNoRuleNotConfigured = errors.New("未配置编码规则，请手动填写资产编号")
	ErrAssetNoConflict          = errors.New("编码生成冲突，请重试或手动填写")
)

// AssetNoParams 编码规则参数（存字典 item 的 remark）
type AssetNoParams struct {
	SeqScope string `json:"seq_scope"`
	Reset    string `json:"reset"`
	Start    int    `json:"start"`
}

// AssetNoRuleView 规则读取/保存接口的响应体
type AssetNoRuleView struct {
	Template   string        `json:"template"`
	Params     AssetNoParams `json:"params"`
	Preview    string        `json:"preview"`
	Configured bool          `json:"configured"`
}

var (
	// 模板中所有 {...} 片段；非法变量在 ValidateAssetNoRule 里逐个拒绝
	assetNoVarRE      = regexp.MustCompile(`\{[^{}]*\}`)
	assetNoSeqRE      = regexp.MustCompile(`^\{SEQ:([1-8])\}$`)
	assetNoLiteralRE  = regexp.MustCompile(`^[A-Za-z0-9\-_./]*$`)
	assetNoScopeEnums = map[string]bool{"global": true, "org": true, "org_category": true}
	assetNoResetEnums = map[string]bool{"never": true, "year": true, "month": true}
)

// DefaultAssetNoRule 返回种子默认值（供 database 启动校验与单测引用）
func DefaultAssetNoRule() (string, string) {
	return database.AssetNoRuleDefaultTemplate, database.AssetNoRuleDefaultRemark
}

// ValidateAssetNoRule 校验模板与参数，返回流水号位宽。
// reset 只承担「配置校验 + UI 引导」，绝不参与取号过滤——周期由模板里的日期变量物理决定。
func ValidateAssetNoRule(tmpl string, params AssetNoParams) (int, error) {
	if strings.TrimSpace(tmpl) == "" {
		return 0, errors.New("模板不能为空")
	}
	if len(tmpl) > 100 {
		return 0, errors.New("模板长度不能超过 100 个字符")
	}
	literal := assetNoVarRE.ReplaceAllString(tmpl, "")
	if !assetNoLiteralRE.MatchString(literal) {
		return 0, errors.New("模板中的固定字符只允许字母、数字与 - _ . /")
	}

	width, seqCount := 0, 0
	for _, v := range assetNoVarRE.FindAllString(tmpl, -1) {
		switch v {
		case "{ORG}", "{CAT}", "{YYYY}", "{MM}", "{DD}", "{YYYYMM}":
			// 合法变量
		default:
			if m := assetNoSeqRE.FindStringSubmatch(v); m != nil {
				width, _ = strconv.Atoi(m[1])
				seqCount++
			} else {
				return 0, fmt.Errorf("不支持的变量 %s", v)
			}
		}
	}
	if seqCount != 1 {
		return 0, errors.New("模板必须包含且只包含一个 {SEQ:N}")
	}

	p, err := normalizeAssetNoParams(params)
	if err != nil {
		return 0, err
	}
	switch p.Reset {
	case "month":
		if !strings.Contains(tmpl, "{MM}") && !strings.Contains(tmpl, "{YYYYMM}") {
			return 0, errors.New("月重置要求模板包含 {YYYYMM} 或 {MM}，否则编号不会按月重置")
		}
	case "year":
		if !strings.Contains(tmpl, "{YYYY}") && !strings.Contains(tmpl, "{YYYYMM}") {
			return 0, errors.New("年重置要求模板包含 {YYYY}，否则编号不会按年重置")
		}
	}

	// 用固定样例预渲染检查长度（单位 SYS、类别 electronic、当前月、起始流水）
	sample := renderAssetNo(tmpl, "SYS", "electronic", time.Now(), p.Start, width)
	if len(sample) > assetNoMaxLength {
		return 0, fmt.Errorf("模板过长，渲染结果超过 %d 个字符", assetNoMaxLength)
	}
	return width, nil
}

func normalizeAssetNoParams(p AssetNoParams) (AssetNoParams, error) {
	if p.SeqScope == "" {
		p.SeqScope = "org_category"
	}
	if p.Reset == "" {
		p.Reset = "month"
	}
	if p.Start == 0 {
		p.Start = 1
	}
	if !assetNoScopeEnums[p.SeqScope] {
		return p, errors.New("seq_scope 只能是 global、org 或 org_category")
	}
	if !assetNoResetEnums[p.Reset] {
		return p, errors.New("reset 只能是 never、year 或 month")
	}
	if p.Start < 1 || p.Start > 99999999 {
		return p, errors.New("start 必须是 1 到 99999999 的整数")
	}
	return p, nil
}

// LoadAssetNoRule 读取字典中的规则。缺失/JSON 非法/模板非法一律降级为 configured=false，
// 不报错、不 panic（保证「规则坏掉」时系统仍可用手动编号）。
func LoadAssetNoRule() (*AssetNoRuleView, error) {
	view := &AssetNoRuleView{Params: AssetNoParams{SeqScope: "org_category", Reset: "month", Start: 1}}
	var dictType models.DictType
	if err := database.DB.Where("code = ?", AssetNoRuleDictCode).First(&dictType).Error; err != nil {
		return view, nil
	}
	var item models.DictItem
	if err := database.DB.Where("dict_type_id = ? AND status = 1", dictType.ID).
		Order("sort ASC, id ASC").First(&item).Error; err != nil {
		return view, nil
	}

	var params AssetNoParams
	if err := json.Unmarshal([]byte(item.Remark), &params); err != nil {
		return view, nil
	}
	params, err := normalizeAssetNoParams(params)
	if err != nil {
		return view, nil
	}
	if _, err := ValidateAssetNoRule(item.Value, params); err != nil {
		return view, nil
	}
	view.Template = item.Value
	view.Params = params
	view.Configured = true
	return view, nil
}

// AssetNoRuleConfigured 供导入行校验判断「空编号是否可接受」
func AssetNoRuleConfigured() bool {
	view, err := LoadAssetNoRule()
	return err == nil && view.Configured
}

// SaveAssetNoRule 保存规则：校验通过后单条 upsert（找到则更新第一条，找不到则创建）
func SaveAssetNoRule(tmpl string, params AssetNoParams) error {
	params, err := normalizeAssetNoParams(params)
	if err != nil {
		return err
	}
	if _, err := ValidateAssetNoRule(tmpl, params); err != nil {
		return err
	}

	var dictType models.DictType
	if err := database.DB.Where("code = ?", AssetNoRuleDictCode).First(&dictType).Error; err != nil {
		dictType = models.DictType{
			Name:        "资产编码规则",
			Code:        AssetNoRuleDictCode,
			Description: "资产编号自动生成规则（单条：value=模板，remark=参数 JSON）",
			Status:      1,
		}
		if err := database.DB.Create(&dictType).Error; err != nil {
			return err
		}
	}
	remark, err := json.Marshal(params)
	if err != nil {
		return err
	}

	var item models.DictItem
	if err := database.DB.Where("dict_type_id = ?", dictType.ID).
		Order("sort ASC, id ASC").First(&item).Error; err == nil {
		return database.DB.Model(&item).Updates(map[string]interface{}{
			"value": tmpl, "remark": string(remark), "status": 1,
		}).Error
	}
	item = models.DictItem{
		DictTypeID: dictType.ID,
		Label:      "资产编码规则",
		Value:      tmpl,
		Remark:     string(remark),
		Sort:       1,
		Status:     1,
	}
	return database.DB.Create(&item).Error
}

// GetAssetNoRuleView 读取已保存规则并给出预览（供 GET /no-rule 与 PUT 响应复用）
func GetAssetNoRuleView(orgID uint, categoryCode string) (*AssetNoRuleView, error) {
	view, err := LoadAssetNoRule()
	if err != nil || !view.Configured {
		return view, err
	}
	cat := strings.TrimSpace(categoryCode)
	if cat == "" {
		cat = defaultAssetCategoryCode()
	}
	no, err := estimateAssetNo(view.Template, view.Params, orgID, cat)
	if err == nil {
		view.Preview = no
	}
	return view, nil
}

// PreviewAssetNo 对「未保存的草稿」做纯计算预览，不写库、无副作用。
func PreviewAssetNo(tmpl string, params AssetNoParams, orgID uint, categoryCode string) (string, error) {
	params, err := normalizeAssetNoParams(params)
	if err != nil {
		return "", err
	}
	if _, err := ValidateAssetNoRule(tmpl, params); err != nil {
		return "", err
	}
	cat := strings.TrimSpace(categoryCode)
	if cat == "" {
		cat = defaultAssetCategoryCode()
	}
	return estimateAssetNo(tmpl, params, orgID, cat)
}

// GenerateAssetNo 生成下一个可用编码（只读估算，不占号；写入方靠唯一索引重试）
func GenerateAssetNo(orgID uint, categoryCode string) (string, error) {
	view, err := LoadAssetNoRule()
	if err != nil {
		return "", err
	}
	if !view.Configured {
		return "", ErrAssetNoRuleNotConfigured
	}
	if strings.TrimSpace(categoryCode) == "" {
		return "", errors.New("资产类别不能为空")
	}
	return estimateAssetNo(view.Template, view.Params, orgID, strings.TrimSpace(categoryCode))
}

// estimateAssetNo 估算下一个编码：按 seq_scope 取历史范围 → 正则提取尾号 → 跳过已占用值。
func estimateAssetNo(tmpl string, params AssetNoParams, orgID uint, categoryCode string) (string, error) {
	width, err := ValidateAssetNoRule(tmpl, params)
	if err != nil {
		return "", err
	}
	now := time.Now()
	orgCode := assetNoOrgCode(orgID)
	seq, err := assetNoNextSeq(tmpl, params, orgID, categoryCode, orgCode, now, width)
	if err != nil {
		return "", err
	}
	for i := 0; i < 1000; i++ {
		candidate := renderAssetNo(tmpl, orgCode, categoryCode, now, seq+i, width)
		if len(candidate) > assetNoMaxLength {
			return "", fmt.Errorf("模板渲染结果超过 %d 个字符", assetNoMaxLength)
		}
		var count int64
		if err := database.DB.Model(&models.Asset{}).Where("asset_no = ?", candidate).Count(&count).Error; err != nil {
			return "", err
		}
		if count == 0 {
			return candidate, nil
		}
	}
	return "", ErrAssetNoConflict
}

// assetNoNextSeq 从历史编码中精确提取最大流水号；格式不符的历史行直接跳过。
func assetNoNextSeq(tmpl string, params AssetNoParams, orgID uint, categoryCode, orgCode string, now time.Time, width int) (int, error) {
	query := database.DB.Model(&models.Asset{})
	if params.SeqScope == "org" || params.SeqScope == "org_category" {
		query = query.Where("org_id = ?", orgID)
	}
	if params.SeqScope == "org_category" {
		query = query.Where("category_code = ?", categoryCode)
	}
	var nos []string
	if err := query.Pluck("asset_no", &nos).Error; err != nil {
		return 0, err
	}

	pattern := assetNoSeqPattern(tmpl, orgCode, categoryCode, now)
	maxTail := 0
	for _, no := range nos {
		tail := ""
		if pattern != nil {
			m := pattern.FindStringSubmatch(no)
			if len(m) < 2 {
				continue
			}
			tail = m[1]
		} else {
			if len(no) < width {
				continue
			}
			tail = no[len(no)-width:]
		}
		if n, err := strconv.Atoi(tail); err == nil && n > maxTail {
			maxTail = n
		}
	}
	if maxTail+1 < params.Start {
		return params.Start, nil
	}
	return maxTail + 1, nil
}

// assetNoSeqPattern 把模板编译成「提取流水号」的正则：
// 变量替换为当前取值，{SEQ:N} 替换为捕获组，字面用 QuoteMeta 转义。
func assetNoSeqPattern(tmpl, orgCode, categoryCode string, now time.Time) *regexp.Regexp {
	var b strings.Builder
	b.WriteString("^")
	last := 0
	for _, loc := range assetNoVarRE.FindAllStringIndex(tmpl, -1) {
		b.WriteString(regexp.QuoteMeta(tmpl[last:loc[0]]))
		v := tmpl[loc[0]:loc[1]]
		if strings.HasPrefix(v, "{SEQ:") {
			b.WriteString(`(\d+)`)
		} else {
			b.WriteString(regexp.QuoteMeta(assetNoVarValue(v, orgCode, categoryCode, now)))
		}
		last = loc[1]
	}
	b.WriteString(regexp.QuoteMeta(tmpl[last:]))
	b.WriteString("$")
	re, err := regexp.Compile(b.String())
	if err != nil {
		return nil
	}
	return re
}

func renderAssetNo(tmpl, orgCode, categoryCode string, now time.Time, seq, width int) string {
	return assetNoVarRE.ReplaceAllStringFunc(tmpl, func(v string) string {
		if strings.HasPrefix(v, "{SEQ:") {
			return fmt.Sprintf("%0*d", width, seq)
		}
		return assetNoVarValue(v, orgCode, categoryCode, now)
	})
}

func assetNoVarValue(v, orgCode, categoryCode string, now time.Time) string {
	switch v {
	case "{ORG}":
		return orgCode
	case "{CAT}":
		return categoryCode
	case "{YYYY}":
		return now.Format("2006")
	case "{MM}":
		return now.Format("01")
	case "{DD}":
		return now.Format("02")
	case "{YYYYMM}":
		return now.Format("200601")
	}
	return ""
}

// assetNoOrgCode 取单位编码；缺失时回退 O<org_id>，不让规则渲染失败
func assetNoOrgCode(orgID uint) string {
	var org models.Org
	if err := database.DB.Select("id", "code").First(&org, orgID).Error; err != nil {
		return fmt.Sprintf("O%d", orgID)
	}
	if code := strings.TrimSpace(org.Code); code != "" {
		return code
	}
	return fmt.Sprintf("O%d", org.ID)
}

func defaultAssetCategoryCode() string {
	var dictType models.DictType
	if err := database.DB.Where("code = ?", "asset_category").First(&dictType).Error; err != nil {
		return "electronic"
	}
	var item models.DictItem
	if err := database.DB.Where("dict_type_id = ? AND status = 1", dictType.ID).
		Order("sort ASC, id ASC").First(&item).Error; err != nil {
		return "electronic"
	}
	if value := strings.TrimSpace(item.Value); value != "" {
		return value
	}
	return "electronic"
}
