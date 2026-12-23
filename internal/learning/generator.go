package learning

import (
	"fmt"
	"math/rand"
)

type GeneratedQuestion struct {
	DTO    QuestionDTO
	Answer string
	Steps  string
}

type GeneratorFunc func(seed Seed) (GeneratedQuestion, error)

var Registry = map[TemplateID]GeneratorFunc{
	"TPL_EXP_PROD_V1": GenExpProdV1,
}

func GenerateQuestion(templateID TemplateID, seed Seed) (GeneratedQuestion, error) {
	gen, ok := Registry[templateID]
	if !ok {
		return GeneratedQuestion{}, fmt.Errorf("%w: %s", ErrUnknownTemplate, templateID)
	}
	return gen(seed)
}

func GenExpProdV1(seed Seed) (GeneratedQuestion, error) {
	if seed == 0 {
		return GeneratedQuestion{}, ErrInvalidSeed
	}
	r := rand.New(rand.NewSource(int64(seed)))

	a := r.Intn(4) + 2 // 2..5
	m := r.Intn(4) + 2 // 2..5
	n := r.Intn(4) + 2 // 2..5
	ans := m + n

	correct := fmt.Sprintf("%d^{%d}", a, ans)
	rawOpts := []string{
		correct,
		fmt.Sprintf("%d^{%d}", a, m*n),
		fmt.Sprintf("%d^{%d}", a*a, ans),
		fmt.Sprintf("%d^{%d}", a, absInt(m-n)),
	}

	seen := make(map[string]bool, 4)
	opts := make([]string, 0, 4)
	for _, o := range rawOpts {
		if !seen[o] {
			seen[o] = true
			opts = append(opts, o)
		}
	}
	for i := 1; len(opts) < 4; i++ {
		cand := fmt.Sprintf("%s_{%d}", correct, i)
		if !seen[cand] {
			seen[cand] = true
			opts = append(opts, cand)
		}
	}
	r.Shuffle(len(opts), func(i, j int) { opts[i], opts[j] = opts[j], opts[i] })

	return GeneratedQuestion{
		DTO: QuestionDTO{
			TemplateID: "TPL_EXP_PROD_V1",
			KCID:       PrimaryKC,
			Seed:       seed,
			Prompt:     fmt.Sprintf(`Sederhanakan bentuk $%d^{%d} \cdot %d^{%d}$.`, a, m, a, n),
			Options:    opts,
		},
		Answer: correct,
		Steps:  fmt.Sprintf(`Basis sama ($%d$), jumlahkan pangkat: $%d + %d = %d \Rightarrow %s$.`, a, m, n, ans, correct),
	}, nil
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}