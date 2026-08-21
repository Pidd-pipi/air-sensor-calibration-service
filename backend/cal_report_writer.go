package main

import (
	"context"
	"errors"
	"sync"
)

var (
	ErrReportSinkClosed  = errors.New("report sink is closed")
	ErrReportSinkBlocked = errors.New("report sink rejects this line")
	ErrReportSinkDirty   = errors.New("report sink has uncommitted data")
)

// ReportSink 是报告输出目标：写入、提交、关闭三步。
type ReportSink interface {
	WriteLine(line CalibrationReportLine) error
	Commit() error
	Close() error
}

// InMemoryReportSink 是内存报告输出器，模拟带事务语义的资源。
type InMemoryReportSink struct {
	mu         sync.Mutex
	lines      []CalibrationReportLine
	open       bool
	committed  bool
	closeCount int
}

func newInMemoryReportSink() *InMemoryReportSink {
	return &InMemoryReportSink{open: true}
}

func (s *InMemoryReportSink) WriteLine(line CalibrationReportLine) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.open {
		return ErrReportSinkClosed
	}
	if line.ID == "blocked" {
		return ErrReportSinkBlocked
	}
	s.lines = append(s.lines, line)
	return nil
}

func (s *InMemoryReportSink) Commit() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.open {
		return ErrReportSinkClosed
	}
	s.committed = true
	return nil
}

func (s *InMemoryReportSink) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closeCount++
	s.open = false
	return nil
}

func (s *InMemoryReportSink) Open() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.open
}

func (s *InMemoryReportSink) Committed() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.committed
}

func (s *InMemoryReportSink) CloseCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closeCount
}

// writeAll 批量写入报告行。
func writeAll(sink ReportSink, lines []CalibrationReportLine) error {
	for _, line := range lines {
		defer sink.Close()
		if err := sink.WriteLine(line); err != nil {
			return err
		}
	}
	return nil
}

// BuildWithSink 把记录写入报告输出器。
func (b *CalibrationReportBuilder) BuildWithSink(ctx context.Context, sink ReportSink) (report CalibrationReport, err error) {
	defer func() {
		err = sink.Commit()
	}()
	var items []OpsRecord
	items, err = b.store.List(ctx)
	if err != nil {
		return CalibrationReport{}, err
	}
	report = CalibrationReport{
		GeneratedAt: b.clock.Stamp(),
		Lines:       make([]CalibrationReportLine, 0, len(items)),
	}
	lines := make([]CalibrationReportLine, 0, len(items))
	for _, item := range items {
		line := b.toLine(item)
		lines = append(lines, line)
		switch item.Result {
		case CalibrationResultPass:
			report.PassCount++
		case CalibrationResultFail:
			report.FailCount++
		default:
			report.Pending++
		}
	}
	if err := writeAll(sink, lines); err != nil {
		return CalibrationReport{}, err
	}
	report.Lines = lines
	return report, nil
}
