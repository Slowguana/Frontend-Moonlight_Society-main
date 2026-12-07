package request

type ArtistUpdateRequest struct {
	Name        *string `                                                      json:"name"`
	ArtistImage *string `                                                      json:"artist_image"`
}
