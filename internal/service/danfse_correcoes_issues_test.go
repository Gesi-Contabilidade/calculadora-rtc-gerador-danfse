package service

import (
	"context"
	"strings"
	"testing"

	"danfse-service/internal/domain/enums"
)

// Testes de regressão das issues #16 (ambGer), #5 (cStat), #3 (totTrib) e
// #11 (leiaute da NT 009), pelo caminho do XML: preparação + apresentação.
// Todos os dados são fictícios.

const xmlNT009Release1 = `<?xml version="1.0" encoding="UTF-8"?>
<NFSe xmlns="http://www.sped.fazenda.gov.br/nfse" versao="1.01">
  <infNFSe Id="NFS35503082262626262000113000000000010326110000001035">
    <xLocEmi>São Paulo</xLocEmi>
    <nNFSe>103</nNFSe>
    <cLocIncid>3550308</cLocIncid>
    <xLocIncid>São Paulo</xLocIncid>
    <ambGer>2</ambGer>
    <tpEmis>1</tpEmis>
    <cStat>100</cStat>
    <dhProc>2026-11-25T10:15:00-03:00</dhProc>
    <emit>
      <CNPJ>62626262000113</CNPJ>
      <xNome>PRESTADORA FICTICIA LTDA</xNome>
      <enderNac><xLgr>RUA DAS FIXTURES</xLgr><nro>100</nro><xBairro>CENTRO</xBairro><cMun>3550308</cMun><UF>SP</UF><CEP>01001000</CEP></enderNac>
    </emit>
    <valores>
      <vCalcAjusteBCISSQN>1900.00</vCalcAjusteBCISSQN>
      <vBC>8000.00</vBC>
      <pAliqAplic>2.00</pAliqAplic>
      <vISSQN>160.00</vISSQN>
      <vTotalRet>150.00</vTotalRet>
      <vLiq>9750.00</vLiq>
    </valores>
    <IBSCBS>
      <cLocalidadeIncid>3550308</cLocalidadeIncid>
      <xLocalidadeIncid>São Paulo</xLocalidadeIncid>
      <valores>
        <vBC>8975.00</vBC>
        <vCalcAjusteBCIBSCBS>400.00</vCalcAjusteBCIBSCBS>
        <uf><pIBSUF>0.10</pIBSUF><pAliqEfetUF>0.10</pAliqEfetUF></uf>
        <mun><pIBSMun>0.00</pIBSMun><pAliqEfetMun>0.00</pAliqEfetMun></mun>
        <fed><pCBS>0.90</pCBS><pAliqEfetCBS>0.90</pAliqEfetCBS></fed>
      </valores>
      <totCIBS>
        <vTotNF>9839.76</vTotNF>
        <gIBS><vIBSTot>8.98</vIBSTot><gIBSUFTot><vIBSUF>8.98</vIBSUF></gIBSUFTot><gIBSMunTot><vIBSMun>0.00</vIBSMun></gIBSMunTot></gIBS>
        <gCBS><vCBS>80.78</vCBS></gCBS>
      </totCIBS>
    </IBSCBS>
    <DPS versao="1.01">
      <infDPS Id="DPS355030826262626200011300001000000000000103">
        <tpAmb>1</tpAmb>
        <dhEmi>2026-11-25T09:30:00-03:00</dhEmi>
        <serie>00001</serie>
        <nDPS>103</nDPS>
        <dCompet>2026-11-25</dCompet>
        <tpEmit>1</tpEmit>
        <finNFSe>0</finNFSe>
        <cLocEmi>3550308</cLocEmi>
        <prest><CNPJ>62626262000113</CNPJ><regTrib><opSimpNac>1</opSimpNac><regEspTrib>0</regEspTrib></regTrib></prest>
        <toma><CNPJ>51515151000113</CNPJ><xNome>TOMADORA FICTICIA LTDA</xNome></toma>
        <serv>
          <locPrest><cLocPrestacao>3550308</cLocPrestacao></locPrest>
          <cServ><cTribNac>170101</cTribNac><xDescServ>Consultoria</xDescServ></cServ>
        </serv>
        <valores>
          <vServPrest><vServ>10000.00</vServ></vServPrest>
          <vDescCondIncond><vDescIncond>100.00</vDescIncond></vDescCondIncond>
          <vAjusteBC>
            <documentos>
              <docAjusteBC><tpAjusteBC>2</tpAjusteBC><vTotDoc>2000.00</vTotDoc><vAjusteAplic>1500.00</vAjusteAplic></docAjusteBC>
            </documentos>
          </vAjusteBC>
          <trib>
            <tribMun><tribISSQN>1</tribISSQN><tpRetISSQN>1</tpRetISSQN></tribMun>
            <tribFed>
              <piscofins><CST>01</CST><vBCPisCofins>10000.00</vBCPisCofins><vPis>65.00</vPis><vCofins>300.00</vCofins><tpRetPisCofins>2</tpRetPisCofins></piscofins>
              <vRetIRRF>150.00</vRetIRRF>
            </tribFed>
            TOTTRIB
          </trib>
        </valores>
        <IBSCBS>
          <cIndOp>100301</cIndOp>
          <valores>
            <trib>
              <CST>000</CST>
              <cClassTrib>000001</cClassTrib>
            </trib>
          </valores>
        </IBSCBS>
      </infDPS>
    </DPS>
  </infNFSe>
</NFSe>`

const totTribValores = `<totTrib><vTotTrib><vTotTribFed>1200.00</vTotTribFed><vTotTribEst>0.00</vTotTribEst><vTotTribMun>160.00</vTotTribMun></vTotTrib></totTrib>`

func xmlNT009(totTrib, cStat string) []byte {
	x := strings.Replace(xmlNT009Release1, "TOTTRIB", totTrib, 1)
	return []byte(strings.Replace(x, "<cStat>100</cStat>", "<cStat>"+cStat+"</cStat>", 1))
}

func prepararEApresentar(t *testing.T, xmlData []byte) (string, string, string, string, string, string, string, string) {
	t.Helper()
	nota, err := NovoServicoPreparacaoDanfse(stubResolverMunicipio).Executar(context.Background(), xmlData, enums.VALIDA)
	if err != nil {
		t.Fatalf("preparação: %v", err)
	}
	doc := NovoServicoApresentacaoDanfse().Apresentar(nota)
	return doc.Cabecalho.AmbienteGerador,
		doc.Cabecalho.TipoAmbiente,
		doc.Acesso.Situacao,
		doc.Acesso.Finalidade,
		doc.Tributacoes.IBSCBS.CSTcClassTrib,
		doc.Tributacoes.Municipal.TotalDeducoes,
		doc.Tributacoes.IBSCBS.ExclusoesReducoesBC,
		montarLinhaTotaisTributos(&nota)
}

func TestIssue16_AmbienteGeradorSistemaNacionalEmProducao(t *testing.T) {
	ambGer, tpAmb, _, _, _, _, _, _ := prepararEApresentar(t, xmlNT009(totTribValores, "100"))
	if ambGer != "Sistema Nacional da NFS-e" {
		t.Fatalf("ambGer 2: esperado %q, obtido %q", "Sistema Nacional da NFS-e", ambGer)
	}
	if tpAmb != "Produção" {
		t.Fatalf("tpAmb 1: esperado %q, obtido %q", "Produção", tpAmb)
	}
}

func TestIssue5_CStatDaNotaDeSubstituicaoEMei(t *testing.T) {
	casos := map[string]string{
		"101": "NFS-e de Substituição Gerada",
		"103": "NFS-e Avulsa",
		"107": "NFS-e MEI",
	}
	for cStat, want := range casos {
		_, _, situacao, _, _, _, _, _ := prepararEApresentar(t, xmlNT009(totTribValores, cStat))
		if situacao != want {
			t.Fatalf("cStat %s: esperado %q, obtido %q", cStat, want, situacao)
		}
	}
}

func TestIssue11_CamposDoLeiauteDaNT009(t *testing.T) {
	_, _, _, finalidade, cst, deducoes, exclusoes, _ := prepararEApresentar(t, xmlNT009(totTribValores, "100"))
	if finalidade != "NFS-e regular" {
		t.Fatalf("finalidade: esperado %q, obtido %q", "NFS-e regular", finalidade)
	}
	if cst != "000 / 000001" {
		t.Fatalf("CST / cClassTrib: esperado %q, obtido %q", "000 / 000001", cst)
	}
	if deducoes != "R$ 1.900,00" {
		t.Fatalf("total deduções: esperado %q, obtido %q", "R$ 1.900,00", deducoes)
	}
	// vDescIncond 100 + vCalcAjusteBCIBSCBS 400 + vISSQN 160 + vPIS 65 + vCOFINS 300
	if exclusoes != "R$ 1.025,00" {
		t.Fatalf("exclusões: esperado %q, obtido %q", "R$ 1.025,00", exclusoes)
	}
}

func TestIssue11_FinalidadeCreditoEDebito(t *testing.T) {
	for valor, want := range map[string]string{"1": "NFS-e de crédito", "2": "NFS-e de débito"} {
		x := strings.Replace(string(xmlNT009(totTribValores, "100")), "<finNFSe>0</finNFSe>", "<finNFSe>"+valor+"</finNFSe>", 1)
		_, _, _, finalidade, _, _, _, _ := prepararEApresentar(t, []byte(x))
		if finalidade != want {
			t.Fatalf("finNFSe %s: esperado %q, obtido %q", valor, want, finalidade)
		}
	}
}

func TestIssue11_AjusteDoIssqnInformadoDiretamente(t *testing.T) {
	x := strings.Replace(string(xmlNT009(totTribValores, "100")),
		"<vAjusteBC>", "<vAjusteBC><vAjusteBCISSQN>100.00</vAjusteBCISSQN>", 1)
	_, _, _, _, _, deducoes, _, _ := prepararEApresentar(t, []byte(x))
	if deducoes != "R$ 2.000,00" {
		t.Fatalf("vAjusteBCISSQN + vCalcAjusteBCISSQN: esperado %q, obtido %q", "R$ 2.000,00", deducoes)
	}
}

func TestIssue11_LeiauteAnteriorContinuaLido(t *testing.T) {
	x := string(xmlNT009(totTribValores, "100"))
	x = strings.Replace(x, "<finNFSe>0</finNFSe>", "", 1)
	x = strings.Replace(x, "<vCalcAjusteBCISSQN>1900.00</vCalcAjusteBCISSQN>", "", 1)
	x = strings.Replace(x, "<vCalcAjusteBCIBSCBS>400.00</vCalcAjusteBCIBSCBS>", "<vCalcReeRepRes>50.00</vCalcReeRepRes>", 1)
	x = strings.Replace(x, "<vAjusteBC>", "<vDedRed><vDR>300.00</vDR></vDedRed><vAjusteBCAntigo>", 1)
	x = strings.Replace(x, "</vAjusteBC>", "</vAjusteBCAntigo>", 1)
	x = strings.Replace(x, "<cIndOp>100301</cIndOp>", "<finNFSe>1</finNFSe><cIndOp>100301</cIndOp>", 1)
	x = strings.Replace(x, "<trib>\n              <CST>000</CST>\n              <cClassTrib>000001</cClassTrib>\n            </trib>",
		"<trib><gIBSCBS><CST>200</CST><cClassTrib>200001</cClassTrib></gIBSCBS></trib>", 1)
	_, _, _, finalidade, cst, deducoes, exclusoes, _ := prepararEApresentar(t, []byte(x))
	if finalidade != "NFS-e de crédito" {
		t.Fatalf("finalidade do leiaute anterior: obtido %q", finalidade)
	}
	if cst != "200 / 200001" {
		t.Fatalf("CST do gIBSCBS: obtido %q", cst)
	}
	if deducoes != "R$ 300,00" {
		t.Fatalf("vDR do leiaute anterior: obtido %q", deducoes)
	}
	// vDescIncond 100 + vCalcReeRepRes 50 + vISSQN 160 + vPIS 65 + vCOFINS 300
	if exclusoes != "R$ 675,00" {
		t.Fatalf("exclusões do leiaute anterior: obtido %q", exclusoes)
	}
}

func TestIssue3_TotTribPeloGrupoPresente(t *testing.T) {
	const prefixo = "Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: "
	casos := []struct {
		nome    string
		totTrib string
		want    string
	}{
		{"simples nacional", `<totTrib><pTotTribSN>6.00</pTotTribSN></totTrib>`, prefixo + "Simples Nacional: 6,00%;"},
		{"percentual zerado", `<totTrib><pTotTrib><pTotTribFed>0.00</pTotTribFed><pTotTribEst>0.00</pTotTribEst><pTotTribMun>0.00</pTotTribMun></pTotTrib></totTrib>`, prefixo + "Federais: 0,00%; Estaduais: 0,00%; Municipais: 0,00%;"},
		{"percentual", `<totTrib><pTotTrib><pTotTribFed>13.45</pTotTribFed><pTotTribEst>0.00</pTotTribEst><pTotTribMun>5.00</pTotTribMun></pTotTrib></totTrib>`, prefixo + "Federais: 13,45%; Estaduais: 0,00%; Municipais: 5,00%;"},
		{"não informado", `<totTrib><indTotTrib>0</indTotTrib></totTrib>`, prefixo + "não informados pelo emitente;"},
		{"valores", totTribValores, prefixo + "Federais: R$ 1.200,00; Estaduais: R$ 0,00; Municipais: R$ 160,00;"},
		{"valores zerados", `<totTrib><vTotTrib><vTotTribFed>0.00</vTotTribFed><vTotTribEst>0.00</vTotTribEst><vTotTribMun>0.00</vTotTribMun></vTotTrib></totTrib>`, prefixo + "Federais: R$ 0,00; Estaduais: R$ 0,00; Municipais: R$ 0,00;"},
		{"sem totTrib", ``, prefixo + "Federais: R$ 0,00; Estaduais: R$ 0,00; Municipais: R$ 0,00;"},
	}
	for _, c := range casos {
		_, _, _, _, _, _, _, linha := prepararEApresentar(t, xmlNT009(c.totTrib, "100"))
		if linha != c.want {
			t.Fatalf("%s: esperado %q, obtido %q", c.nome, c.want, linha)
		}
	}
}
