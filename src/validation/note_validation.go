package validation

type CreateNote struct {
	Title string `json:"title" validate:"required,max=200" example:"My awesome note"`
	Body  string `json:"body" validate:"required" example:"This is the content of my note"`
}

type UpdateNote struct {
	Title    *string `json:"title,omitempty" validate:"omitempty,max=200" example:"Updated note title"`
	Body     *string `json:"body,omitempty" validate:"omitempty" example:"Updated note content"`
	ImageURL *string `json:"image_url,omitempty" validate:"omitempty,url" example:"https://example.com/image.jpg"`
}

type QueryNote struct {
	Page  int     `validate:"omitempty,number,min=1,max=1000"`
	Limit int     `validate:"omitempty,number,min=1,max=100"`
	Q     *string `validate:"omitempty,max=100"`
}
