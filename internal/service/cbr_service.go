package service

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/beevik/etree"
	"github.com/sirupsen/logrus"
)

const (
	cbrURL        = "https://www.cbr.ru/DailyInfoWebServ/DailyInfo.asmx"
	bankMarginPct = 5.0
)

type CBRService struct {
	log    *logrus.Logger
	client *http.Client
}

func NewCBRService(log *logrus.Logger) *CBRService {
	return &CBRService{
		log:    log,
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *CBRService) GetKeyRate() (float64, error) {
	soap := s.buildSOAPRequest()
	body, err := s.sendRequest(soap)
	if err != nil {
		s.log.WithError(err).Error("Ошибка запроса к ЦБ РФ (SOAP)")
		return 0, err
	}
	rate, err := s.parseXMLResponse(body)
	if err != nil {
		s.log.WithError(err).Error("Ошибка разбора XML-ответа ЦБ РФ")
		return 0, err
	}
	rate += bankMarginPct
	s.log.WithField("rate", rate).Info("Ключевая ставка ЦБ РФ получена")
	return rate, nil
}

func (s *CBRService) buildSOAPRequest() string {
	from := time.Now().AddDate(0, 0, -30).Format("2006-01-02")
	to := time.Now().Format("2006-01-02")
	return fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<soap12:Envelope xmlns:soap12="http://www.w3.org/2003/05/soap-envelope">
  <soap12:Body>
    <KeyRate xmlns="http://web.cbr.ru/">
      <fromDate>%s</fromDate>
      <ToDate>%s</ToDate>
    </KeyRate>
  </soap12:Body>
</soap12:Envelope>`, from, to)
}

func (s *CBRService) sendRequest(soapBody string) ([]byte, error) {
	req, err := http.NewRequest("POST", cbrURL, bytes.NewBufferString(soapBody))
	if err != nil {
		return nil, fmt.Errorf("формирование запроса: %w", err)
	}
	req.Header.Set("Content-Type", "application/soap+xml; charset=utf-8")
	req.Header.Set("SOAPAction", "http://web.cbr.ru/KeyRate")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("выполнение HTTP-запроса: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("чтение тела ответа: %w", err)
	}
	return raw, nil
}

func (s *CBRService) parseXMLResponse(raw []byte) (float64, error) {
	doc := etree.NewDocument()
	if err := doc.ReadFromBytes(raw); err != nil {
		return 0, fmt.Errorf("разбор XML: %w", err)
	}
	elements := doc.FindElements("//diffgram/KeyRate/KR")
	if len(elements) == 0 {
		return 0, errors.New("данные о ключевой ставке не найдены в ответе ЦБ РФ")
	}
	rateEl := elements[0].FindElement("./Rate")
	if rateEl == nil {
		return 0, errors.New("элемент Rate отсутствует в ответе ЦБ РФ")
	}
	var rate float64
	if _, err := fmt.Sscanf(rateEl.Text(), "%f", &rate); err != nil {
		return 0, fmt.Errorf("разбор значения ставки: %w", err)
	}
	return rate, nil
}
