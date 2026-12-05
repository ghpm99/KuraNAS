package accesscontrol

import (
	"database/sql"
	"errors"
	"fmt"
	"net/netip"
	"strings"
	"sync"
	"sync/atomic"

	"nas-go/api/pkg/database"
)

type allowedPrefixesByEntryID map[int]netip.Prefix

type Service struct {
	Repository RepositoryInterface

	allowedPrefixes      atomic.Value
	allowedPrefixesWrite sync.Mutex
}

func NewService(repository RepositoryInterface) ServiceInterface {
	service := &Service{Repository: repository}
	service.allowedPrefixes.Store(allowedPrefixesByEntryID{})
	if err := service.Reload(); err != nil {
		// An unreadable whitelist must not take the server down: it just
		// means only loopback can get in until the table is reachable.
		fmt.Printf("accesscontrol: initial whitelist load failed: %v\n", err)
	}
	return service
}

func (s *Service) withTransaction(fn func(tx *sql.Tx) error) error {
	return database.ExecOptionalTx(s.Repository.GetDbContext(), fn)
}

// normalizeCIDR validates and canonicalizes user input: a bare IP becomes a
// /32 (IPv4) or /128 (IPv6) prefix, IPv4-mapped IPv6 addresses are unmapped,
// and the prefix is masked to its canonical form (192.168.1.7/24 → 192.168.1.0/24).
func normalizeCIDR(input string) (netip.Prefix, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return netip.Prefix{}, ErrEmptyAllowedIPInput
	}

	if strings.Contains(trimmed, "/") {
		prefix, err := netip.ParsePrefix(trimmed)
		if err != nil {
			return netip.Prefix{}, ErrInvalidCIDR
		}
		prefix, err = prefix.Addr().Unmap().Prefix(prefix.Bits())
		if err != nil {
			return netip.Prefix{}, ErrInvalidCIDR
		}
		return prefix, nil
	}

	addr, err := netip.ParseAddr(trimmed)
	if err != nil {
		return netip.Prefix{}, ErrInvalidCIDR
	}
	addr = addr.Unmap()
	return netip.PrefixFrom(addr, addr.BitLen()), nil
}

func (s *Service) GetAllowedIPs() ([]AllowedIPDto, error) {
	models, err := s.Repository.GetAll()
	if err != nil {
		return nil, fmt.Errorf("GetAllowedIPs: %w", err)
	}

	dtos := make([]AllowedIPDto, 0, len(models))
	for _, model := range models {
		dtos = append(dtos, model.ToDto())
	}
	return dtos, nil
}

func (s *Service) findDuplicate(cidr string, ignoreID int) (bool, error) {
	models, err := s.Repository.GetAll()
	if err != nil {
		return false, err
	}
	for _, model := range models {
		if model.CIDR == cidr && model.ID != ignoreID {
			return true, nil
		}
	}
	return false, nil
}

func (s *Service) CreateAllowedIP(dto CreateAllowedIPDto) (AllowedIPDto, error) {
	prefix, err := normalizeCIDR(dto.CIDR)
	if err != nil {
		return AllowedIPDto{}, err
	}

	duplicated, err := s.findDuplicate(prefix.String(), 0)
	if err != nil {
		return AllowedIPDto{}, fmt.Errorf("CreateAllowedIP: %w", err)
	}
	if duplicated {
		return AllowedIPDto{}, ErrDuplicateAllowedIP
	}

	model := AllowedIPModel{
		CIDR:    prefix.String(),
		Label:   strings.TrimSpace(dto.Label),
		Enabled: true,
	}

	var created AllowedIPModel
	err = s.withTransaction(func(tx *sql.Tx) error {
		var createErr error
		created, createErr = s.Repository.Create(tx, model)
		return createErr
	})
	if err != nil {
		return AllowedIPDto{}, fmt.Errorf("CreateAllowedIP: %w", err)
	}

	s.applySavedEntry(created)
	return created.ToDto(), nil
}

func (s *Service) UpdateAllowedIP(id int, dto UpdateAllowedIPDto) (AllowedIPDto, error) {
	if id <= 0 {
		return AllowedIPDto{}, ErrInvalidAllowedIPID
	}

	existing, err := s.Repository.GetByID(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return AllowedIPDto{}, ErrAllowedIPNotFound
		}
		return AllowedIPDto{}, fmt.Errorf("UpdateAllowedIP get by id: %w", err)
	}

	if dto.CIDR != nil {
		prefix, normErr := normalizeCIDR(*dto.CIDR)
		if normErr != nil {
			return AllowedIPDto{}, normErr
		}
		existing.CIDR = prefix.String()
	}
	if dto.Label != nil {
		existing.Label = strings.TrimSpace(*dto.Label)
	}
	if dto.Enabled != nil {
		existing.Enabled = *dto.Enabled
	}

	duplicated, err := s.findDuplicate(existing.CIDR, id)
	if err != nil {
		return AllowedIPDto{}, fmt.Errorf("UpdateAllowedIP: %w", err)
	}
	if duplicated {
		return AllowedIPDto{}, ErrDuplicateAllowedIP
	}

	var updated AllowedIPModel
	err = s.withTransaction(func(tx *sql.Tx) error {
		var updateErr error
		updated, updateErr = s.Repository.Update(tx, existing)
		return updateErr
	})
	if err != nil {
		return AllowedIPDto{}, fmt.Errorf("UpdateAllowedIP: %w", err)
	}

	s.applySavedEntry(updated)
	return updated.ToDto(), nil
}

func (s *Service) DeleteAllowedIP(id int) error {
	if id <= 0 {
		return ErrInvalidAllowedIPID
	}

	err := s.withTransaction(func(tx *sql.Tx) error {
		return s.Repository.Delete(tx, id)
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrAllowedIPNotFound
		}
		return fmt.Errorf("DeleteAllowedIP: %w", err)
	}

	s.forgetEntry(id)
	return nil
}

func (s *Service) IsAllowed(addr netip.Addr) bool {
	// Strip any IPv4-mapping and scope id: a zoned address (fe80::1%eth0)
	// never matches a prefix, so the zone must go before Contains.
	addr = addr.Unmap().WithZone("")

	prefixes, _ := s.allowedPrefixes.Load().(allowedPrefixesByEntryID)
	for _, prefix := range prefixes {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

func (s *Service) DescribeClient(addr netip.Addr) (ClientAccessDto, error) {
	addr = addr.Unmap().WithZone("")
	description := ClientAccessDto{IP: addr.String()}
	if addr.IsLoopback() {
		description.Allowed = true
		description.IsLoopback = true
		return description, nil
	}

	matchedEntryID, isMatched := s.mostSpecificMatchingEntryID(addr)
	if !isMatched {
		return description, nil
	}
	description.Allowed = true

	matchedModel, err := s.Repository.GetByID(matchedEntryID)
	if errors.Is(err, sql.ErrNoRows) {
		return description, nil
	}
	if err != nil {
		return ClientAccessDto{}, fmt.Errorf("DescribeClient: %w", err)
	}
	matchedEntry := matchedModel.ToDto()
	description.MatchedEntry = &matchedEntry
	return description, nil
}

func (s *Service) mostSpecificMatchingEntryID(addr netip.Addr) (int, bool) {
	prefixes, _ := s.allowedPrefixes.Load().(allowedPrefixesByEntryID)
	bestEntryID := 0
	bestBits := -1
	for entryID, prefix := range prefixes {
		if !prefix.Contains(addr) {
			continue
		}
		isMoreSpecific := prefix.Bits() > bestBits
		isTieWithLowerID := prefix.Bits() == bestBits && entryID < bestEntryID
		if isMoreSpecific || isTieWithLowerID {
			bestEntryID = entryID
			bestBits = prefix.Bits()
		}
	}
	return bestEntryID, bestBits >= 0
}

// Reload rebuilds the whitelist cache from the database. It runs at boot;
// mutations keep the cache in step by applying the row they just saved, so a
// failed re-read can never leave the cache behind a committed change.
func (s *Service) Reload() error {
	models, err := s.Repository.GetAll()
	if err != nil {
		return fmt.Errorf("Reload: %w", err)
	}

	prefixes := allowedPrefixesByEntryID{}
	for _, model := range models {
		if prefix, isUsable := usablePrefixOf(model); isUsable {
			prefixes[model.ID] = prefix
		}
	}

	s.allowedPrefixesWrite.Lock()
	defer s.allowedPrefixesWrite.Unlock()
	s.allowedPrefixes.Store(prefixes)
	return nil
}

func (s *Service) applySavedEntry(model AllowedIPModel) {
	s.replaceCachedPrefixes(func(prefixes allowedPrefixesByEntryID) {
		delete(prefixes, model.ID)
		if prefix, isUsable := usablePrefixOf(model); isUsable {
			prefixes[model.ID] = prefix
		}
	})
}

func (s *Service) forgetEntry(id int) {
	s.replaceCachedPrefixes(func(prefixes allowedPrefixesByEntryID) {
		delete(prefixes, id)
	})
}

func (s *Service) replaceCachedPrefixes(change func(prefixes allowedPrefixesByEntryID)) {
	s.allowedPrefixesWrite.Lock()
	defer s.allowedPrefixesWrite.Unlock()

	current, _ := s.allowedPrefixes.Load().(allowedPrefixesByEntryID)
	updatedPrefixes := make(allowedPrefixesByEntryID, len(current)+1)
	for entryID, prefix := range current {
		updatedPrefixes[entryID] = prefix
	}
	change(updatedPrefixes)
	s.allowedPrefixes.Store(updatedPrefixes)
}

func usablePrefixOf(model AllowedIPModel) (netip.Prefix, bool) {
	if !model.Enabled {
		return netip.Prefix{}, false
	}
	prefix, err := netip.ParsePrefix(model.CIDR)
	if err != nil {
		fmt.Printf("accesscontrol: skipping invalid stored cidr %q: %v\n", model.CIDR, err)
		return netip.Prefix{}, false
	}
	return prefix, true
}
