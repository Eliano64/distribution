package membership

import (
	"encoding/json"
	"math/rand"
	"net"
	"sync"
	"time"
)

type Status string

const (
	StatusAlive Status = "alive"
	StatusLeft  Status = "left"
	StatusDead  Status = "dead"
)

type Member struct {
	ID        int       `json:"id"`
	UDP       string    `json:"udp"`
	Status    Status    `json:"status"`
	Heartbeat uint64    `json:"heartbeat"`
	UpdatedAt time.Time `json:"updated_at"`
}

type WireMsg struct {
	Type      string            `json:"type"`
	FromID    int               `json:"from_id"`
	FromUDP   string            `json:"from_udp"`
	Members   map[int]Member    `json:"members,omitempty"`
}

type Mode string

const (
	ModeLeader Mode = "leader"
	ModeGossip Mode = "gossip"
)

type Config struct {
	SelfID        int
	SelfUDP       string
	Mode          Mode
	IntroducerUDP string
	LeaderUDP     string

	FailureTimeout time.Duration
	TickInterval   time.Duration
	Fanout         int
}

type Service struct {
	cfg Config

	mu       sync.Mutex
	members  map[int]Member
	conn     *net.UDPConn
	stopOnce sync.Once
	stopCh   chan struct{}
	rand     *rand.Rand
}

func New(cfg Config) (*Service, error) {
	addr, err := net.ResolveUDPAddr("udp", cfg.SelfUDP)
	if err != nil {
		return nil, err
	}
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	s := &Service{
		cfg:     cfg,
		members: map[int]Member{},
		conn:    conn,
		stopCh:  make(chan struct{}),
		rand:    rand.New(rand.NewSource(time.Now().UnixNano() + int64(cfg.SelfID))),
	}
	s.members[cfg.SelfID] = Member{ID: cfg.SelfID, UDP: cfg.SelfUDP, Status: StatusAlive, Heartbeat: 1, UpdatedAt: now}
	return s, nil
}

func (s *Service) Start() {
	go s.recvLoop()
	go s.tickLoop()
	s.bootstrap()
}

func (s *Service) Stop() {
	s.stopOnce.Do(func() {
		close(s.stopCh)
		_ = s.conn.Close()
	})
}

func (s *Service) bootstrap() {
	if s.cfg.Mode == ModeLeader {
		if s.cfg.SelfUDP != s.cfg.LeaderUDP {
			_ = s.sendTo(s.cfg.LeaderUDP, WireMsg{Type: "join", FromID: s.cfg.SelfID, FromUDP: s.cfg.SelfUDP})
		}
		return
	}
	if s.cfg.Mode == ModeGossip {
		if s.cfg.SelfUDP != s.cfg.IntroducerUDP {
			_ = s.sendTo(s.cfg.IntroducerUDP, WireMsg{Type: "join", FromID: s.cfg.SelfID, FromUDP: s.cfg.SelfUDP})
		}
	}
}

func (s *Service) MembersSnapshot() map[int]Member {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[int]Member, len(s.members))
	for k, v := range s.members {
		out[k] = v
	}
	return out
}

func (s *Service) MarkLeft() {
	s.mu.Lock()
	m := s.members[s.cfg.SelfID]
	m.Status = StatusLeft
	m.Heartbeat++
	m.UpdatedAt = time.Now()
	s.members[s.cfg.SelfID] = m
	s.mu.Unlock()

	if s.cfg.Mode == ModeLeader {
		if s.cfg.SelfUDP != s.cfg.LeaderUDP {
			_ = s.sendTo(s.cfg.LeaderUDP, WireMsg{Type: "leave", FromID: s.cfg.SelfID, FromUDP: s.cfg.SelfUDP})
		}
		return
	}

	s.gossipOnce()
}

func (s *Service) tickLoop() {
	tk := time.NewTicker(s.cfg.TickInterval)
	defer tk.Stop()
	for {
		select {
		case <-s.stopCh:
			return
		case <-tk.C:
			s.onTick()
		}
	}
}

func (s *Service) onTick() {
	now := time.Now()

	s.mu.Lock()
	self := s.members[s.cfg.SelfID]
	if self.Status == StatusAlive {
		self.Heartbeat++
		self.UpdatedAt = now
		s.members[s.cfg.SelfID] = self
	}

	if s.cfg.Mode == ModeLeader && s.cfg.SelfUDP == s.cfg.LeaderUDP {
		for id, m := range s.members {
			if id == s.cfg.SelfID || m.Status != StatusAlive {
				continue
			}
			if now.Sub(m.UpdatedAt) > s.cfg.FailureTimeout {
				m.Status = StatusDead
				m.UpdatedAt = now
				s.members[id] = m
			}
		}
		s.mu.Unlock()
		s.broadcastMembership()
		return
	}

	if s.cfg.Mode == ModeGossip {
		for id, m := range s.members {
			if id == s.cfg.SelfID || m.Status != StatusAlive {
				continue
			}
			if now.Sub(m.UpdatedAt) > s.cfg.FailureTimeout {
				m.Status = StatusDead
				m.UpdatedAt = now
				s.members[id] = m
			}
		}
		s.mu.Unlock()
		s.gossipOnce()
		return
	}

	s.mu.Unlock()
	if s.cfg.Mode == ModeLeader {
		_ = s.sendTo(s.cfg.LeaderUDP, WireMsg{Type: "heartbeat", FromID: s.cfg.SelfID, FromUDP: s.cfg.SelfUDP})
	}
}

func (s *Service) recvLoop() {
	buf := make([]byte, 64*1024)
	for {
		n, addr, err := s.conn.ReadFromUDP(buf)
		if err != nil {
			select {
			case <-s.stopCh:
				return
			default:
				continue
			}
		}
		var msg WireMsg
		if err := json.Unmarshal(buf[:n], &msg); err != nil {
			continue
		}
		s.handleMsg(msg, addr)
	}
}

func (s *Service) handleMsg(msg WireMsg, addr *net.UDPAddr) {
	now := time.Now()

	switch s.cfg.Mode {
	case ModeLeader:
		s.handleLeaderMsg(msg, addr, now)
	case ModeGossip:
		s.handleGossipMsg(msg, addr, now)
	}
}

func (s *Service) handleLeaderMsg(msg WireMsg, addr *net.UDPAddr, now time.Time) {
	if s.cfg.SelfUDP != s.cfg.LeaderUDP {
		if msg.Type == "members" && msg.Members != nil {
			s.mergeMembers(msg.Members, now)
		}
		return
	}

	switch msg.Type {
	case "join":
		s.mu.Lock()
		s.members[msg.FromID] = Member{ID: msg.FromID, UDP: msg.FromUDP, Status: StatusAlive, Heartbeat: 1, UpdatedAt: now}
		s.mu.Unlock()
		s.broadcastMembership()
	case "leave":
		s.mu.Lock()
		m := s.members[msg.FromID]
		m.Status = StatusLeft
		m.UpdatedAt = now
		s.members[msg.FromID] = m
		s.mu.Unlock()
		s.broadcastMembership()
	case "heartbeat":
		s.mu.Lock()
		m := s.members[msg.FromID]
		if m.ID == 0 {
			m.ID = msg.FromID
			m.UDP = msg.FromUDP
		}
		if m.Status == "" {
			m.Status = StatusAlive
		}
		m.Heartbeat++
		m.UpdatedAt = now
		s.members[msg.FromID] = m
		s.mu.Unlock()
	default:
		_ = addr
	}
}

func (s *Service) broadcastMembership() {
	members := s.MembersSnapshot()
	for _, m := range members {
		if m.Status != StatusAlive {
			continue
		}
		if m.UDP == s.cfg.SelfUDP {
			continue
		}
		_ = s.sendTo(m.UDP, WireMsg{Type: "members", FromID: s.cfg.SelfID, FromUDP: s.cfg.SelfUDP, Members: members})
	}
}

func (s *Service) handleGossipMsg(msg WireMsg, addr *net.UDPAddr, now time.Time) {
	switch msg.Type {
	case "join":
		if s.cfg.SelfUDP != s.cfg.IntroducerUDP {
			return
		}
		s.mu.Lock()
		s.members[msg.FromID] = Member{ID: msg.FromID, UDP: msg.FromUDP, Status: StatusAlive, Heartbeat: 1, UpdatedAt: now}
		members := make(map[int]Member, len(s.members))
		for k, v := range s.members {
			members[k] = v
		}
		s.mu.Unlock()
		_ = s.sendTo(msg.FromUDP, WireMsg{Type: "members", FromID: s.cfg.SelfID, FromUDP: s.cfg.SelfUDP, Members: members})
		s.gossipOnce()
	case "members", "gossip":
		if msg.Members != nil {
			s.mergeMembers(msg.Members, now)
		}
	case "leave":
		s.mu.Lock()
		m := s.members[msg.FromID]
		m.Status = StatusLeft
		m.UpdatedAt = now
		s.members[msg.FromID] = m
		s.mu.Unlock()
		s.gossipOnce()
	default:
		_ = addr
	}
}

func (s *Service) mergeMembers(in map[int]Member, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, incoming := range in {
		cur, ok := s.members[id]
		if !ok {
			incoming.UpdatedAt = now
			if incoming.Status == "" {
				incoming.Status = StatusAlive
			}
			s.members[id] = incoming
			continue
		}
		if incoming.Heartbeat > cur.Heartbeat {
			incoming.UpdatedAt = now
			s.members[id] = incoming
			continue
		}
		if incoming.Heartbeat == cur.Heartbeat && statusRank(incoming.Status) > statusRank(cur.Status) {
			incoming.UpdatedAt = now
			s.members[id] = incoming
		}
	}
}

func statusRank(s Status) int {
	switch s {
	case StatusAlive:
		return 1
	case StatusLeft:
		return 2
	case StatusDead:
		return 3
	default:
		return 0
	}
}

func (s *Service) gossipOnce() {
	members := s.MembersSnapshot()
	targets := make([]string, 0, len(members))
	for _, m := range members {
		if m.Status != StatusAlive {
			continue
		}
		if m.UDP == s.cfg.SelfUDP {
			continue
		}
		targets = append(targets, m.UDP)
	}
	if len(targets) == 0 {
		return
	}
	s.rand.Shuffle(len(targets), func(i, j int) { targets[i], targets[j] = targets[j], targets[i] })
	fanout := s.cfg.Fanout
	if fanout <= 0 {
		fanout = 3
	}
	if fanout > len(targets) {
		fanout = len(targets)
	}
	for i := 0; i < fanout; i++ {
		_ = s.sendTo(targets[i], WireMsg{Type: "gossip", FromID: s.cfg.SelfID, FromUDP: s.cfg.SelfUDP, Members: members})
	}
}

func (s *Service) sendTo(udpAddr string, msg WireMsg) error {
	addr, err := net.ResolveUDPAddr("udp", udpAddr)
	if err != nil {
		return err
	}
	b, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	_, err = s.conn.WriteToUDP(b, addr)
	return err
}

