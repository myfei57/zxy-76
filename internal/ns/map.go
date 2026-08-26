package ns

func (r *Registry) SensorPosition(id string) (int, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	position, ok := r.sensorMap[id]
	return position, ok
}
