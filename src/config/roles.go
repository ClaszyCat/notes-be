package config

var allRoles = map[string][]string{
	"user":  {"getUsers", "getNotes", "createNotes", "updateNotes", "deleteNotes"},
	"admin": {"getUsers", "manageUsers", "getNotes", "createNotes", "updateNotes", "deleteNotes"},
}

var Roles = getKeys(allRoles)
var RoleRights = allRoles

func getKeys(m map[string][]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
