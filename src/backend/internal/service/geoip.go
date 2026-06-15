package service

import (
	"context"
	"log"
	"net"
	"net/netip"
	"sync"

	"speedtest/internal/domain"
	"speedtest/internal/repository"

	"github.com/oschwald/geoip2-golang"
)

var countryNames = map[string]string{
	"AD": "Andorra", "AE": "ОАЭ", "AF": "Афганистан", "AG": "Антигуа и Барбуда",
	"AL": "Албания", "AM": "Армения", "AO": "Ангола", "AR": "Аргентина",
	"AT": "Австрия", "AU": "Австралия", "AZ": "Азербайджан", "BA": "Босния и Герцеговина",
	"BB": "Барбадос", "BD": "Бангладеш", "BE": "Бельгия", "BF": "Буркина-Фасо",
	"BG": "Болгария", "BH": "Бахрейн", "BI": "Бурунди", "BJ": "Бенин",
	"BN": "Бруней", "BO": "Боливия", "BR": "Бразилия", "BS": "Багамы",
	"BT": "Бутан", "BW": "Ботсвана", "BY": "Беларусь", "BZ": "Белиз",
	"CA": "Канада", "CD": "ДР Конго", "CF": "ЦАР", "CG": "Конго",
	"CH": "Швейцария", "CI": "Кот-д'Ивуар", "CL": "Чили", "CM": "Камерун",
	"CN": "Китай", "CO": "Колумбия", "CR": "Коста-Рика", "CU": "Куба",
	"CV": "Кабо-Верде", "CY": "Кипр", "CZ": "Чехия", "DE": "Германия",
	"DJ": "Джибути", "DK": "Дания", "DM": "Доминика", "DO": "Доминикана",
	"DZ": "Алжир", "EC": "Эквадор", "EE": "Эстония", "EG": "Египет",
	"ER": "Эритрея", "ES": "Испания", "ET": "Эфиопия", "FI": "Финляндия",
	"FJ": "Фиджи", "FR": "Франция", "GA": "Габон", "GB": "Великобритания",
	"GD": "Гренада", "GE": "Грузия", "GH": "Гана", "GM": "Гамбия",
	"GN": "Гвинея", "GQ": "Экваториальная Гвинея", "GR": "Греция", "GT": "Гватемала",
	"GW": "Гвинея-Бисау", "GY": "Гайана", "HK": "Гонконг", "HN": "Гондурас",
	"HR": "Хорватия", "HT": "Гаити", "HU": "Венгрия", "ID": "Индонезия",
	"IE": "Ирландия", "IL": "Израиль", "IN": "Индия", "IQ": "Ирак",
	"IR": "Иран", "IS": "Исландия", "IT": "Италия", "JM": "Ямайка",
	"JO": "Иордания", "JP": "Япония", "KE": "Кения", "KG": "Киргизия",
	"KH": "Камбоджа", "KM": "Коморы", "KN": "Сент-Китс и Невис", "KP": "КНДР",
	"KR": "Южная Корея", "KW": "Кувейт", "KZ": "Казахстан", "LA": "Лаос",
	"LB": "Ливан", "LC": "Сент-Люсия", "LI": "Лихтенштейн", "LK": "Шри-Ланка",
	"LR": "Либерия", "LS": "Лесото", "LT": "Литва", "LU": "Люксембург",
	"LV": "Латвия", "LY": "Ливия", "MA": "Марокко", "MC": "Монако",
	"MD": "Молдова", "ME": "Черногория", "MG": "Мадагаскар", "MK": "Северная Македония",
	"ML": "Мали", "MM": "Мьянма", "MN": "Монголия", "MO": "Макао",
	"MR": "Мавритания", "MT": "Мальта", "MU": "Маврикий", "MV": "Мальдивы",
	"MW": "Малави", "MX": "Мексика", "MY": "Малайзия", "MZ": "Мозамбик",
	"NA": "Намибия", "NE": "Нигер", "NG": "Нигерия", "NI": "Никарагуа",
	"NL": "Нидерланды", "NO": "Норвегия", "NP": "Непал", "NZ": "Новая Зеландия",
	"OM": "Оман", "PA": "Панама", "PE": "Перу", "PG": "Папуа — Новая Гвинея",
	"PH": "Филиппины", "PK": "Пакистан", "PL": "Польша", "PR": "Пуэрто-Рико",
	"PS": "Палестина", "PT": "Португалия", "PY": "Парагвай", "QA": "Катар",
	"RO": "Румыния", "RS": "Сербия", "RU": "Россия", "RW": "Руанда",
	"SA": "Саудовская Аравия", "SB": "Соломоновы Острова", "SC": "Сейшелы",
	"SD": "Судан", "SE": "Швеция", "SG": "Сингапур", "SI": "Словения",
	"SK": "Словакия", "SL": "Сьерра-Леоне", "SM": "Сан-Марино", "SN": "Сенегал",
	"SO": "Сомали", "SR": "Суринам", "SS": "Южный Судан", "ST": "Сан-Томе и Принсипи",
	"SV": "Сальвадор", "SY": "Сирия", "SZ": "Эсватини", "TD": "Чад",
	"TG": "Того", "TH": "Таиланд", "TJ": "Таджикистан", "TL": "Восточный Тимор",
	"TM": "Туркменистан", "TN": "Тунис", "TR": "Турция", "TT": "Тринидад и Тобаго",
	"TW": "Тайвань", "TZ": "Танзания", "UA": "Украина", "UG": "Уганда",
	"US": "США", "UY": "Уругвай", "UZ": "Узбекистан", "VA": "Ватикан",
	"VC": "Сент-Винсент и Гренадины", "VE": "Венесуэла", "VN": "Вьетнам", "YE": "Йемен",
	"ZA": "ЮАР", "ZM": "Замбия", "ZW": "Зимбабве",
}

type GeoIPService struct {
	db       *geoip2.Reader
	networks *repository.NetworkRepository
	geo      *repository.GeoDataRepository
	mu       sync.RWMutex
	cidrs    []networkEntry
}

type networkEntry struct {
	network domain.IPNetwork
	prefix  netip.Prefix
}

type IPLookupResult struct {
	CountryCode string
	CountryName string
	ASN         string
	ISP         string
	Location    string
	NetworkName string
	NetworkIcon string
	IsCustom    bool
	NetworkID   *string
	Source      string
}

func NewGeoIPService(dbPath string, networks *repository.NetworkRepository, geo *repository.GeoDataRepository) *GeoIPService {
	svc := &GeoIPService{networks: networks, geo: geo}
	if dbPath != "" {
		if reader, err := geoip2.Open(dbPath); err == nil {
			svc.db = reader
			log.Printf("geoip: loaded database from %s", dbPath)
		} else {
			log.Printf("geoip: database not available (%v), using custom networks only", err)
		}
	}
	return svc
}

func (s *GeoIPService) Close() {
	if s.db != nil {
		_ = s.db.Close()
	}
}

func (s *GeoIPService) ReloadNetworks(ctx context.Context) error {
	nets, err := s.networks.ListActive(ctx)
	if err != nil {
		return err
	}
	entries := make([]networkEntry, 0, len(nets))
	for _, n := range nets {
		prefix, err := netip.ParsePrefix(n.CIDR)
		if err != nil {
			log.Printf("geoip: skip invalid CIDR %q: %v", n.CIDR, err)
			continue
		}
		entries = append(entries, networkEntry{network: n, prefix: prefix})
	}
	s.mu.Lock()
	s.cidrs = entries
	s.mu.Unlock()
	return nil
}

func (s *GeoIPService) Lookup(ctx context.Context, ipStr string) IPLookupResult {
	result := IPLookupResult{Source: "unknown"}

	ip := net.ParseIP(ipStr)
	if ip == nil {
		return result
	}

	// Check custom networks first
	s.mu.RLock()
	cidrs := s.cidrs
	s.mu.RUnlock()

	addr, err := netip.ParseAddr(ipStr)
	if err == nil {
		for _, e := range cidrs {
			if e.prefix.Contains(addr) {
				n := e.network
				result.CountryCode = n.CountryCode
				result.CountryName = countryName(n.CountryCode)
				result.ASN = n.ASN
				result.ISP = n.ISP
				result.Location = n.Location
				result.NetworkName = n.Name
				result.NetworkIcon = n.IconPath
				result.IsCustom = true
				result.Source = "custom"
				id := n.ID.String()
				result.NetworkID = &id
				if n.CountryCode == "" && n.Location != "" {
					result.CountryName = n.Location
				}
				s.collect(ctx, ipStr, result)
				return result
			}
		}
	}

	// GeoIP database lookup
	if s.db != nil {
		record, err := s.db.Country(ip)
		if err == nil && record.Country.IsoCode != "" {
			result.CountryCode = record.Country.IsoCode
			result.CountryName = countryName(record.Country.IsoCode)
			if name, ok := record.Country.Names["ru"]; ok && name != "" {
				result.CountryName = name
			} else if name, ok := record.Country.Names["en"]; ok && name != "" {
				result.CountryName = name
			}
			result.Source = "geoip"
		}
	}

	// Check cached geodata
	if cached, err := s.geo.Get(ctx, ipStr); err == nil && cached != nil {
		if result.CountryCode == "" && cached.CountryCode != "" {
			result.CountryCode = cached.CountryCode
			result.CountryName = cached.CountryName
		}
		if result.ASN == "" {
			result.ASN = cached.ASN
		}
		if result.ISP == "" {
			result.ISP = cached.ISP
		}
	}

	s.collect(ctx, ipStr, result)
	return result
}

func (s *GeoIPService) collect(ctx context.Context, ip string, r IPLookupResult) {
	var networkID *string
	if r.NetworkID != nil {
		networkID = r.NetworkID
	}
	_ = s.geo.Upsert(ctx, &domain.IPGeoData{
		IPAddress:   ip,
		CountryCode: r.CountryCode,
		CountryName: r.CountryName,
		ASN:         r.ASN,
		ISP:         r.ISP,
		Source:      r.Source,
	})
	_ = networkID // network_id stored via upsert if needed
}

func (s *GeoIPService) GetGeoStats(ctx context.Context) (map[string]int, error) {
	return s.geo.CountByCountry(ctx)
}

func countryName(code string) string {
	if name, ok := countryNames[code]; ok {
		return name
	}
	return code
}
