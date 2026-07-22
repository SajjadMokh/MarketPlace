package logging

func MaskPhone(phone string) string {

	if len(phone) < 7 {
		return "***"
	}

	return phone[:5] + "****" + phone[len(phone)-3:]
}


func MaskToken(token string) string {

	if len(token) < 10 {
		return "***"
	}

	return token[:5] + "..." + token[len(token)-5:]
}