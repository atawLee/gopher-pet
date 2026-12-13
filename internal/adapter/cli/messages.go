package cli

import (
	"gopher-pet/internal/application"
	"gopher-pet/internal/domain"
	"gopher-pet/internal/rendering"
)

var messages = map[domain.Outcome]string{
	domain.Invalid:        "1~4 중 하나를 골라 줘. 종료하려면 q를 눌러 줘.",
	domain.Welcome:        "안녕! 2를 눌러서 첫 보물을 찾아보자!",
	domain.WelcomeBack:    "다시 왔구나! 오늘은 뭘 찾을까?",
	domain.InvalidName:    "이름은 1~12자로 지어 줘.",
	domain.Full:           "배가 빵빵해! 같이 땅 파러 갈까?",
	domain.Fed:            "오독오독… 도토리 한 알 더 없나?",
	domain.Hungry:         "꼬르륵… 밥부터 먹자!",
	domain.Tired:          "하아암… 낮잠부터 잘래.",
	domain.Pebble:         "두더지 굴에서 발견한 보물은 조약돌!  +2 XP",
	domain.Clover:         "두더지 굴에서 발견한 보물은 네잎클로버!  +4 XP",
	domain.Acorn:          "두더지 굴에서 발견한 보물은 황금 도토리!  +8 XP",
	domain.Rested:         "쿨쿨… 꿈에서 거대한 도토리를 봤어. 이제 힘이 넘쳐!",
	domain.NoCommit:       "커밋이 있는 Git 저장소에서 실행해 줘!",
	domain.AlreadyClaimed: "이 커밋 간식은 이미 먹었어!",
	domain.Rewarded:       "커밋 쿠키다! 배부르게 잘 먹었어.  +5 XP",
}

func message(t application.Turn) string {
	msg := messages[t.Outcome]
	if t.Outcome == domain.Renamed {
		msg = "이제 " + t.Pet.Name + "라고 불러 줘!"
	}
	if t.Evolved {
		msg += "  " + rendering.Stage(t.Pet) + "로 진화!"
	}
	return msg
}
