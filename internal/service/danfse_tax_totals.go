package service

import (
	"danfse-service/internal/domain/models"
	"danfse-service/internal/domain/presentation"
	"fmt"
)

const prefixoTotaisTributos = "Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: "

// montarLinhaTotaisTributos gera a linha fixa de totais aproximados de tributos
// conforme Lei nº 12.741/2012.
//
// Quando o totTrib veio do XML, o formato segue o grupo da escolha presente
// (issue #3): vTotTrib em reais, pTotTrib em percentual (inclusive zerado),
// pTotTribSN como "Simples Nacional: X,XX%" e indTotTrib = 0 como "não
// informados pelo emitente". Montado em memória (sem grupo), vale a regra
// antiga: qualquer total monetário positivo => reais; senão qualquer percentual
// positivo => percentual; senão o Simples Nacional, se houver; senão zeros.
func montarLinhaTotaisTributos(nota *models.NFSe) string {
	totaisTributos := nota.InfNFSe.DPS.InfDPS.Valores.Trib.TotTrib

	switch totaisTributos.Grupo {
	case models.GrupoTotTribValor:
		return linhaMonetaria(totaisTributos.VTotTrib)
	case models.GrupoTotTribPercentual:
		return linhaPercentual(totaisTributos.PTotTrib)
	case models.GrupoTotTribSN:
		return linhaSimplesNacional(*totaisTributos.PTotTribSN)
	case models.GrupoTotTribIndicador:
		return prefixoTotaisTributos + "não informados pelo emitente;"
	}

	valores := totaisTributos.VTotTrib
	if valores.VTotTribFed > 0 || valores.VTotTribEst > 0 || valores.VTotTribMun > 0 {
		return linhaMonetaria(valores)
	}

	percentuais := totaisTributos.PTotTrib
	if percentuais.PTotTribFed > 0 || percentuais.PTotTribEst > 0 || percentuais.PTotTribMun > 0 {
		return linhaPercentual(percentuais)
	}

	if totaisTributos.PTotTribSN != nil {
		return linhaSimplesNacional(*totaisTributos.PTotTribSN)
	}

	return prefixoTotaisTributos + "Federais: R$ 0,00; Estaduais: R$ 0,00; Municipais: R$ 0,00;"
}

func linhaMonetaria(v models.VTotTrib) string {
	return fmt.Sprintf(
		prefixoTotaisTributos+"Federais: %s; Estaduais: %s; Municipais: %s;",
		presentation.FormatarMoeda(v.VTotTribFed),
		presentation.FormatarMoeda(v.VTotTribEst),
		presentation.FormatarMoeda(v.VTotTribMun),
	)
}

func linhaPercentual(p models.PTotTrib) string {
	return fmt.Sprintf(
		prefixoTotaisTributos+"Federais: %s; Estaduais: %s; Municipais: %s;",
		presentation.FormatarPercentual(p.PTotTribFed),
		presentation.FormatarPercentual(p.PTotTribEst),
		presentation.FormatarPercentual(p.PTotTribMun),
	)
}

func linhaSimplesNacional(percentual float64) string {
	return fmt.Sprintf(prefixoTotaisTributos+"Simples Nacional: %s;", presentation.FormatarPercentual(percentual))
}
