package console

import (
	"time"

	"github.com/google/uuid"

	"substation/internal/device"
	"substation/internal/rule"
	"substation/internal/sensor"
	"substation/internal/store"
)

// SeedDemo writes a small but complete demonstration dataset when the store
// is empty.
func (s *Server) SeedDemo() error {
	st, err := s.ns.RegisterStation("220kV 智能变电站", "华东")
	if err != nil {
		return err
	}
	iv1, err := s.ns.RegisterInterval(st.ID, "PD01", "1号配电室", "高压室")
	if err != nil {
		return err
	}
	iv2, err := s.ns.RegisterInterval(st.ID, "JB01", "继保室", "二次室")
	if err != nil {
		return err
	}

	fan1, err := s.devices.Register(st.ID, iv1.ID, device.KindFan, "1号排风机", "")
	if err != nil {
		return err
	}
	pump1, err := s.devices.Register(st.ID, iv1.ID, device.KindPump, "消防水泵", "")
	if err != nil {
		return err
	}
	_, err = s.devices.Register(st.ID, iv1.ID, device.KindAC, "空调机组", "")
	if err != nil {
		return err
	}
	fan2, err := s.devices.Register(st.ID, iv2.ID, device.KindVent, "继保室排烟风机", "")
	if err != nil {
		return err
	}
	door1, err := s.doors.Register("主控室门禁", iv1.ID)
	if err != nil {
		return err
	}
	door2, err := s.doors.Register("继保室门禁", iv2.ID)
	if err != nil {
		return err
	}

	_, err = s.sensors.Register(iv1.ID, sensor.KindTemperature, "1号温感")
	if err != nil {
		return err
	}
	if _, err := s.sensors.Register(iv1.ID, sensor.KindHumidity, "1号湿感"); err != nil {
		return err
	}
	_, err = s.sensors.Register(iv2.ID, sensor.KindSF6, "SF6 检测仪")
	if err != nil {
		return err
	}

	if err := s.env.SetThreshold(iv1.ID, 35, 2); err != nil {
		return err
	}
	r1, err := s.rules.Create("温度联动", "temp>35", []rule.RuleAction{
		{DeviceID: fan1.ID, Action: device.ActionStart},
		{DeviceID: pump1.ID, Action: device.ActionStart},
	})
	if err != nil {
		return err
	}
	if err := s.rules.Activate(r1.ID, 1, "sha256:seed-v1"); err != nil {
		return err
	}

	if err := s.sfd.Configure(iv2.ID, 1000, 50, fan2.ID, door2.ID); err != nil {
		return err
	}
	now := s.clk.Now()
	permanent := store.DoorGrant{
		ID:        uuid.NewString(),
		DoorID:    door1.ID,
		SubjectID: "值班员甲",
		Kind:      store.GrantPermanent,
		Priority:  10,
		ValidFrom: now.Add(-24 * time.Hour),
		Active:    true,
	}
	if err := store.SaveGrant(s.root, permanent); err != nil {
		return err
	}
	if err := s.quotas.Configure(iv1.ID, 10000); err != nil {
		return err
	}
	_, _ = s.audits.Record("system.seed", st.ID, "演示数据初始化完成", true)
	return nil
}
