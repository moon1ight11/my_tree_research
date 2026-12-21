package logger

func (l *slogLogger) Debug(msg string, kv ...any) { l.l.Debug(msg, kv...) }
func (l *slogLogger) Info(msg string, kv ...any)  { l.l.Info(msg, kv...) }
func (l *slogLogger) Warn(msg string, kv ...any)  { l.l.Warn(msg, kv...) }
func (l *slogLogger) Error(msg string, kv ...any) { l.l.Error(msg, kv...) }

func (l *slogLogger) With(kv ...any) Logger {
	return &slogLogger{l: l.l.With(kv...), close: l.close}
}

func (l *slogLogger) Close() error {
	if l.close != nil {
		return l.close.Close()
	}
	return nil
}
