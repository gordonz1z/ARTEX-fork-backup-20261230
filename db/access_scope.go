package db

// FindingCompanyIDs returns the companies attached to a finding's task.
func (d *DB) FindingCompanyIDs(findingID int64) ([]int64, error) {
	var taskID *int64
	err := d.QueryRow(`SELECT task_id FROM findings WHERE id=$1`, findingID).Scan(&taskID)
	if err != nil {
		return nil, err
	}
	if taskID == nil {
		return nil, nil
	}
	return d.TaskCompanyIDs(*taskID)
}

// CanAccessAll reports whether the profile can access every company attached
// to a resource. An unassigned resource is administrator-only.
func (a AccessProfile) CanAccessAll(companyIDs []int64, permission string) bool {
	if a.IsAdmin {
		return true
	}
	if len(companyIDs) == 0 {
		return false
	}
	for _, id := range companyIDs {
		if !a.Has(id, permission) {
			return false
		}
	}
	return true
}
