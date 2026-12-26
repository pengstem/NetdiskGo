package fakepan

import (
	"archive/zip"
	"bytes"
	"sync"
)

// A small workbook for the demo drive. Generate it once, without an Office
// installation or a binary fixture in the repository.
var sampleBudget = sync.OnceValue(func() []byte {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	add := func(name, xml string) {
		w, err := z.Create(name)
		if err != nil {
			panic(err)
		}
		if _, err := w.Write([]byte(xml)); err != nil {
			panic(err)
		}
	}
	add("[Content_Types].xml", `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
		<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
		<Default Extension="xml" ContentType="application/xml"/>
		<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>
		<Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>
	</Types>`)
	add("_rels/.rels", `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
		<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/>
	</Relationships>`)
	add("xl/workbook.xml", `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
		<sheets><sheet name="旅行预算" sheetId="1" r:id="rId1"/></sheets>
	</workbook>`)
	add("xl/_rels/workbook.xml.rels", `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
		<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/>
	</Relationships>`)
	add("xl/worksheets/sheet1.xml", `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
		<cols><col min="1" max="2" width="18" customWidth="1"/></cols>
		<sheetData>
			<row r="1"><c r="A1" t="inlineStr"><is><t>项目</t></is></c><c r="B1" t="inlineStr"><is><t>预算（元）</t></is></c></row>
			<row r="2"><c r="A2" t="inlineStr"><is><t>交通</t></is></c><c r="B2"><v>1200</v></c></row>
			<row r="3"><c r="A3" t="inlineStr"><is><t>住宿</t></is></c><c r="B3"><v>1800</v></c></row>
			<row r="4"><c r="A4" t="inlineStr"><is><t>合计</t></is></c><c r="B4"><f>SUM(B2:B3)</f><v>3000</v></c></row>
		</sheetData>
		<printOptions gridLines="1"/>
	</worksheet>`)
	if err := z.Close(); err != nil {
		panic(err)
	}
	return b.Bytes()
})
