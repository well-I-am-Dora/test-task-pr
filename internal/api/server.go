package api

type Server struct {
	teamService        teamService
	userService        userService
	pullRequestService pullRequestService
}

func NewServer(
	teamService teamService,
	userService userService,
	pullRequestService pullRequestService,
) *Server {
	return &Server{
		teamService:        teamService,
		userService:        userService,
		pullRequestService: pullRequestService,
	}
}
