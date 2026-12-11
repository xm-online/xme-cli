package prompt

import "fmt"

// Fake is a scripted Prompter for tests. Each method consumes the next queued answer.
type Fake struct {
	Texts    []string
	Selects  []string
	Confirms []bool
	Secrets  []string
	// Abort makes every call return ErrAborted.
	Abort bool
	// Rejections records validation messages of rejected Text answers.
	Rejections []string
}

// Text consumes queued answers until validate accepts one; rejected answers are recorded.
func (f *Fake) Text(_ string, validate func(string) error) (string, error) {
	if f.Abort {
		return "", ErrAborted
	}
	for len(f.Texts) > 0 {
		ans := f.Texts[0]
		f.Texts = f.Texts[1:]
		if validate != nil {
			if err := validate(ans); err != nil {
				f.Rejections = append(f.Rejections, err.Error())
				continue
			}
		}
		return ans, nil
	}
	return "", ErrAborted
}

// Select consumes the next queued answer, which must be one of options.
func (f *Fake) Select(_ string, options []string) (string, error) {
	if f.Abort || len(f.Selects) == 0 {
		return "", ErrAborted
	}
	ans := f.Selects[0]
	f.Selects = f.Selects[1:]
	for _, o := range options {
		if o == ans {
			return ans, nil
		}
	}
	return "", fmt.Errorf("fake select: %q is not one of %v", ans, options)
}

// Confirm consumes the next queued answer.
func (f *Fake) Confirm(_ string) (bool, error) {
	if f.Abort || len(f.Confirms) == 0 {
		return false, ErrAborted
	}
	ans := f.Confirms[0]
	f.Confirms = f.Confirms[1:]
	return ans, nil
}

// Secret consumes queued secrets until validate accepts one; rejected ones are skipped.
func (f *Fake) Secret(_ string, validate func(string) error) (string, error) {
	if f.Abort {
		return "", ErrAborted
	}
	for len(f.Secrets) > 0 {
		ans := f.Secrets[0]
		f.Secrets = f.Secrets[1:]
		if validate != nil && validate(ans) != nil {
			continue
		}
		return ans, nil
	}
	return "", ErrAborted
}
