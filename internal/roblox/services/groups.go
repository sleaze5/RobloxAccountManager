package services

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sleaze5/RobloxAccountManager/internal/games"
	"github.com/sleaze5/RobloxAccountManager/internal/roblox"
)

// The group API shapes below were verified against signed-in responses on
// 2026-11-19. Roblox calls groups communities on its website, but its APIs
// keep the group names.
const (
	groupMemberPageSize       = 100
	groupSearchPageSize       = 25
	groupGamePageSize         = 50
	groupRelationshipPageSize = 50
	groupNameHistoryPageSize  = 10
	maxGroupNameLength        = 100
	// MaxGroupShoutLength is the limit that the groups metadata API reports
	// as groupStatusMaxLength.
	MaxGroupShoutLength = 255
	// MaxGroupDescriptionLength is the longest description that Roblox saves.
	MaxGroupDescriptionLength   = 1000
	maxGroupSearchKeywordLength = 50
	minGroupSearchKeywordLength = 2
)

// GroupSummary is what a list of groups shows about each group.
type GroupSummary struct {
	GroupID              int64  `json:"groupId"`
	Name                 string `json:"name"`
	Description          string `json:"description"`
	MemberCount          int64  `json:"memberCount"`
	HasVerifiedBadge     bool   `json:"hasVerifiedBadge"`
	IsPublicEntryAllowed bool   `json:"isPublicEntryAllowed"`
	IconURL              string `json:"iconUrl"`
}

// GroupUser is a Roblox user as a group API lists one, such as the owner, a
// member, or the poster of a shout.
type GroupUser struct {
	UserID           int64  `json:"userId"`
	Username         string `json:"username"`
	DisplayName      string `json:"displayName"`
	HasVerifiedBadge bool   `json:"hasVerifiedBadge"`
}

type GroupShout struct {
	Body   string    `json:"body"`
	Poster GroupUser `json:"poster"`
	// UpdatedAtMs is when the shout was posted, or 0 when Roblox leaves it
	// out.
	UpdatedAtMs int64 `json:"updatedAtMs"`
}

type GroupDetails struct {
	Group GroupSummary `json:"group"`
	// Owner is nil for a group that nobody owns.
	Owner    *GroupUser  `json:"owner"`
	Shout    *GroupShout `json:"shout"`
	IsLocked bool        `json:"isLocked"`
}

type GroupRole struct {
	RoleID      int64  `json:"roleId"`
	Name        string `json:"name"`
	Rank        int64  `json:"rank"`
	MemberCount int64  `json:"memberCount"`
}

// UserGroup is a group that a user belongs to, with the user's role.
type UserGroup struct {
	Group GroupSummary `json:"group"`
	Role  GroupRole    `json:"role"`
}

type GroupPermissions struct {
	CanViewShout          bool `json:"canViewShout"`
	CanPostShout          bool `json:"canPostShout"`
	CanChangeRank         bool `json:"canChangeRank"`
	CanAcceptJoinRequests bool `json:"canAcceptJoinRequests"`
	CanRemoveMembers      bool `json:"canRemoveMembers"`
	CanSpendFunds         bool `json:"canSpendFunds"`
	CanManageGames        bool `json:"canManageGames"`
	// CanConfigure allows editing the description and the other settings.
	CanConfigure bool `json:"canConfigure"`
}

// GroupMembership is how the account belongs to a group. A rank of 0 means
// the account is a guest, not a member.
type GroupMembership struct {
	Role              GroupRole        `json:"role"`
	IsPrimary         bool             `json:"isPrimary"`
	IsPendingJoin     bool             `json:"isPendingJoin"`
	IsOwner           bool             `json:"isOwner"`
	CanViewMemberList bool             `json:"canViewMemberList"`
	Permissions       GroupPermissions `json:"permissions"`
}

type GroupMember struct {
	User GroupUser `json:"user"`
	Role GroupRole `json:"role"`
}

type GroupMemberPage struct {
	Members    []GroupMember `json:"members"`
	NextCursor string        `json:"nextCursor"`
}

type GroupJoinRequest struct {
	User          GroupUser `json:"user"`
	RequestedAtMs int64     `json:"requestedAtMs"`
}

type GroupJoinRequestPage struct {
	Requests   []GroupJoinRequest `json:"requests"`
	NextCursor string             `json:"nextCursor"`
}

type GroupNameChange struct {
	Name        string `json:"name"`
	ChangedAtMs int64  `json:"changedAtMs"`
}

type GroupSearchPage struct {
	Groups     []GroupSummary `json:"groups"`
	NextCursor string         `json:"nextCursor"`
}

// GroupGame is a game that a group owns. IsPrivate marks a game that only
// people with access can play, which the public game list of the group
// leaves out.
type GroupGame struct {
	Place       games.Place `json:"place"`
	IsPrivate   bool        `json:"isPrivate"`
	Visits      int64       `json:"visits"`
	UpdatedAtMs int64       `json:"updatedAtMs"`
}

type GroupGamePage struct {
	Games      []GroupGame `json:"games"`
	NextCursor string      `json:"nextCursor"`
}

// GroupRelationship is whether a related group is an ally or an enemy.
type GroupRelationship string

const (
	GroupAllies  GroupRelationship = "allies"
	GroupEnemies GroupRelationship = "enemies"
)

type listedGroupUser struct {
	UserID           int64  `json:"userId"`
	Username         string `json:"username"`
	DisplayName      string `json:"displayName"`
	HasVerifiedBadge bool   `json:"hasVerifiedBadge"`
}

func (listedUser listedGroupUser) user() GroupUser {
	return GroupUser{
		UserID: listedUser.UserID, Username: boundedText(listedUser.Username, maxGroupNameLength),
		DisplayName:      boundedText(listedUser.DisplayName, maxGroupNameLength),
		HasVerifiedBadge: listedUser.HasVerifiedBadge,
	}
}

type listedGroupRole struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Rank        int64  `json:"rank"`
	MemberCount int64  `json:"memberCount"`
	// IsBase marks the base role that Roblox lists beside the member role
	// under the same name, and that the website hides.
	IsBase bool `json:"isBase"`
}

func (listedRole listedGroupRole) role() GroupRole {
	return GroupRole{RoleID: listedRole.ID, Name: boundedText(listedRole.Name, maxGroupNameLength), Rank: min(max(listedRole.Rank, 0), 255), MemberCount: max(listedRole.MemberCount, 0)}
}

type listedGroup struct {
	ID                 int64            `json:"id"`
	Name               string           `json:"name"`
	Description        string           `json:"description"`
	Owner              *listedGroupUser `json:"owner"`
	Shout              *listedShout     `json:"shout"`
	MemberCount        int64            `json:"memberCount"`
	PublicEntryAllowed bool             `json:"publicEntryAllowed"`
	HasVerifiedBadge   bool             `json:"hasVerifiedBadge"`
	IsLocked           bool             `json:"isLocked"`
}

type listedShout struct {
	Body    string           `json:"body"`
	Poster  *listedGroupUser `json:"poster"`
	Updated string           `json:"updated"`
}

func (group listedGroup) summary() GroupSummary {
	return GroupSummary{
		GroupID: group.ID, Name: boundedText(group.Name, maxGroupNameLength),
		Description: boundedText(group.Description, MaxGroupDescriptionLength),
		MemberCount: max(group.MemberCount, 0), HasVerifiedBadge: group.HasVerifiedBadge,
		IsPublicEntryAllowed: group.PublicEntryAllowed,
	}
}

func (group listedGroup) details() GroupDetails {
	details := GroupDetails{Group: group.summary(), IsLocked: group.IsLocked}
	if group.Owner != nil && group.Owner.UserID > 0 {
		owner := group.Owner.user()
		details.Owner = &owner
	}
	if group.Shout != nil && strings.TrimSpace(group.Shout.Body) != "" {
		details.Shout = &GroupShout{Body: boundedText(group.Shout.Body, MaxGroupShoutLength), UpdatedAtMs: robloxTimeMs(group.Shout.Updated)}
		if group.Shout.Poster != nil {
			details.Shout.Poster = group.Shout.Poster.user()
		}
	}
	return details
}

func groupsAddress(path string, query url.Values) *url.URL {
	return &url.URL{Scheme: "https", Host: "groups.roblox.com", Path: path, RawQuery: query.Encode()}
}

func groupPath(groupID int64, suffix string) string {
	return "/v1/groups/" + strconv.FormatInt(groupID, 10) + suffix
}

func invalidGroupData(endpoint string) error {
	return &roblox.Error{Kind: roblox.KindProtocol, Endpoint: endpoint, Message: "Could not load the group. Try again later."}
}

// readGroupData reads a group response, which can be larger than a profile
// detail, such as a list of groups with their descriptions.
func (service *Users) readGroupData(ctx context.Context, accountID, version int64, endpoint string, address *url.URL, target any) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	return service.readLargeAccountDetails(ctx, accountID, version, endpoint, address, target, "Could not load the group. Try again later.")
}

func validateGroupCursor(cursor, endpoint string) error {
	if len(cursor) > maxCursorLength {
		return &roblox.Error{Kind: roblox.KindProtocol, Endpoint: endpoint, Message: "This page has expired. Refresh the group."}
	}
	return nil
}

// UserGroups lists the groups that the user belongs to, with the user's role
// in each.
func (service *Users) UserGroups(ctx context.Context, accountID, version, userID int64) ([]UserGroup, error) {
	const endpoint = "groups-user"
	var payload struct {
		Data *[]struct {
			Group listedGroup     `json:"group"`
			Role  listedGroupRole `json:"role"`
		} `json:"data"`
	}
	address := groupsAddress("/v1/users/"+strconv.FormatInt(userID, 10)+"/groups/roles", url.Values{"includeLocked": {"true"}})
	if err := service.readGroupData(ctx, accountID, version, endpoint, address, &payload); err != nil {
		return nil, err
	}
	if payload.Data == nil {
		return nil, invalidGroupData(endpoint)
	}
	userGroups := make([]UserGroup, 0, len(*payload.Data))
	for _, listedMembership := range *payload.Data {
		if listedMembership.Group.ID > 0 {
			userGroups = append(userGroups, UserGroup{Group: listedMembership.Group.summary(), Role: listedMembership.Role.role()})
		}
	}
	return userGroups, nil
}

// PendingGroups lists the groups that the account asked to join and that have
// not answered yet.
func (service *Users) PendingGroups(ctx context.Context, accountID, version int64) ([]GroupSummary, error) {
	const endpoint = "groups-pending"
	var payload struct {
		Data *[]listedGroup `json:"data"`
	}
	if err := service.readGroupData(ctx, accountID, version, endpoint, groupsAddress("/v1/user/groups/pending", nil), &payload); err != nil {
		return nil, err
	}
	if payload.Data == nil {
		return nil, invalidGroupData(endpoint)
	}
	pendingGroups := make([]GroupSummary, 0, len(*payload.Data))
	for _, listedGroup := range *payload.Data {
		if listedGroup.ID > 0 {
			pendingGroups = append(pendingGroups, listedGroup.summary())
		}
	}
	return pendingGroups, nil
}

// SearchGroups finds groups by name. Roblox rejects keywords shorter than 2
// characters.
func (service *Users) SearchGroups(ctx context.Context, accountID, version int64, keyword, cursor string) (GroupSearchPage, error) {
	const endpoint = "groups-search"
	keyword = strings.TrimSpace(keyword)
	if length := utf8.RuneCountInString(keyword); length < minGroupSearchKeywordLength || length > maxGroupSearchKeywordLength {
		return GroupSearchPage{}, &roblox.Error{Kind: roblox.KindProtocol, Endpoint: endpoint, Message: "Enter 2 to 50 characters to search groups."}
	}
	if err := validateGroupCursor(cursor, endpoint); err != nil {
		return GroupSearchPage{}, err
	}
	query := url.Values{"keyword": {keyword}, "limit": {strconv.Itoa(groupSearchPageSize)}}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	var payload struct {
		NextPageCursor *string        `json:"nextPageCursor"`
		Data           *[]listedGroup `json:"data"`
	}
	if err := service.readGroupData(ctx, accountID, version, endpoint, groupsAddress("/v1/groups/search", query), &payload); err != nil {
		return GroupSearchPage{}, err
	}
	nextCursor, isNextCursorValid := nextCursorOf(payload.NextPageCursor)
	if payload.Data == nil || len(*payload.Data) > groupSearchPageSize || !isNextCursorValid {
		return GroupSearchPage{}, invalidGroupData(endpoint)
	}
	page := GroupSearchPage{Groups: make([]GroupSummary, 0, len(*payload.Data)), NextCursor: nextCursor}
	for _, listedGroup := range *payload.Data {
		if listedGroup.ID > 0 {
			page.Groups = append(page.Groups, listedGroup.summary())
		}
	}
	return page, nil
}

func (service *Users) GroupDetails(ctx context.Context, accountID, version, groupID int64) (GroupDetails, error) {
	const endpoint = "group-details"
	var payload listedGroup
	if err := service.readGroupData(ctx, accountID, version, endpoint, groupsAddress(groupPath(groupID, ""), nil), &payload); err != nil {
		return GroupDetails{}, err
	}
	if payload.ID != groupID {
		return GroupDetails{}, invalidGroupData(endpoint)
	}
	return payload.details(), nil
}

// GroupSummaryByID reads a group by its ID. It reports false when no group
// has the ID, which Roblox reports as a bad request.
func (service *Users) GroupSummaryByID(ctx context.Context, accountID, version, groupID int64) (GroupSummary, bool, error) {
	details, err := service.GroupDetails(ctx, accountID, version, groupID)
	if remote, isRemote := errors.AsType[*roblox.Error](err); isRemote && (remote.Status == http.StatusBadRequest || remote.Status == http.StatusNotFound) {
		return GroupSummary{}, false, nil
	}
	if err != nil {
		return GroupSummary{}, false, err
	}
	return details.Group, true, nil
}

func (service *Users) GroupMembership(ctx context.Context, accountID, version, groupID int64) (GroupMembership, error) {
	const endpoint = "group-membership"
	var payload struct {
		IsPrimary     bool `json:"isPrimary"`
		IsPendingJoin bool `json:"isPendingJoin"`
		UserRole      *struct {
			Role listedGroupRole `json:"role"`
		} `json:"userRole"`
		Permissions struct {
			GroupPostsPermissions struct {
				ViewStatus   bool `json:"viewStatus"`
				PostToStatus bool `json:"postToStatus"`
			} `json:"groupPostsPermissions"`
			GroupMembershipPermissions struct {
				ChangeRank    bool `json:"changeRank"`
				InviteMembers bool `json:"inviteMembers"`
				RemoveMembers bool `json:"removeMembers"`
			} `json:"groupMembershipPermissions"`
			GroupEconomyPermissions struct {
				SpendGroupFunds  bool `json:"spendGroupFunds"`
				ManageGroupGames bool `json:"manageGroupGames"`
			} `json:"groupEconomyPermissions"`
		} `json:"permissions"`
		CanConfigure      bool `json:"canConfigure"`
		CanViewMemberList bool `json:"canViewMemberList"`
		IsOwner           bool `json:"isOwner"`
	}
	if err := service.readGroupData(ctx, accountID, version, endpoint, groupsAddress(groupPath(groupID, "/membership"), nil), &payload); err != nil {
		return GroupMembership{}, err
	}
	if payload.UserRole == nil {
		return GroupMembership{}, invalidGroupData(endpoint)
	}
	permissions := payload.Permissions
	return GroupMembership{
		Role: payload.UserRole.Role.role(), IsPrimary: payload.IsPrimary, IsPendingJoin: payload.IsPendingJoin,
		IsOwner: payload.IsOwner, CanViewMemberList: payload.CanViewMemberList,
		Permissions: GroupPermissions{
			CanViewShout: permissions.GroupPostsPermissions.ViewStatus, CanPostShout: permissions.GroupPostsPermissions.PostToStatus,
			CanChangeRank: permissions.GroupMembershipPermissions.ChangeRank, CanAcceptJoinRequests: permissions.GroupMembershipPermissions.InviteMembers,
			CanRemoveMembers: permissions.GroupMembershipPermissions.RemoveMembers, CanSpendFunds: permissions.GroupEconomyPermissions.SpendGroupFunds,
			CanManageGames: permissions.GroupEconomyPermissions.ManageGroupGames, CanConfigure: payload.CanConfigure,
		},
	}, nil
}

// GroupRoles lists the roles of the group from the lowest rank, without the
// guest role, which no member holds, and without the base role, which
// repeats the member role.
func (service *Users) GroupRoles(ctx context.Context, accountID, version, groupID int64) ([]GroupRole, error) {
	const endpoint = "group-roles"
	var payload struct {
		Roles *[]listedGroupRole `json:"roles"`
	}
	if err := service.readGroupData(ctx, accountID, version, endpoint, groupsAddress(groupPath(groupID, "/roles"), nil), &payload); err != nil {
		return nil, err
	}
	if payload.Roles == nil {
		return nil, invalidGroupData(endpoint)
	}
	roles := make([]GroupRole, 0, len(*payload.Roles))
	for _, listedRole := range *payload.Roles {
		if listedRole.ID > 0 && listedRole.Rank > 0 && !listedRole.IsBase {
			roles = append(roles, listedRole.role())
		}
	}
	slices.SortStableFunc(roles, func(first, second GroupRole) int { return int(first.Rank - second.Rank) })
	return roles, nil
}

// GroupMembers reads one page of the members, newest first, or of the
// members of the role when role is not nil.
func (service *Users) GroupMembers(ctx context.Context, accountID, version, groupID int64, role *GroupRole, cursor string) (GroupMemberPage, error) {
	const endpoint = "group-members"
	if err := validateGroupCursor(cursor, endpoint); err != nil {
		return GroupMemberPage{}, err
	}
	query := newestFirstPageQuery(groupMemberPageSize, cursor)
	var (
		page GroupMemberPage
		err  error
	)
	if role == nil {
		page, err = service.everyGroupMember(ctx, accountID, version, groupID, query)
	} else {
		page, err = service.groupRoleMembers(ctx, accountID, version, groupID, *role, query)
	}
	if err != nil {
		return GroupMemberPage{}, groupMemberListError(err, endpoint)
	}
	return page, nil
}

func (service *Users) everyGroupMember(ctx context.Context, accountID, version, groupID int64, query url.Values) (GroupMemberPage, error) {
	const endpoint = "group-members"
	var payload struct {
		NextPageCursor *string `json:"nextPageCursor"`
		Data           *[]struct {
			User listedGroupUser `json:"user"`
			Role listedGroupRole `json:"role"`
		} `json:"data"`
	}
	if err := service.readGroupData(ctx, accountID, version, endpoint, groupsAddress(groupPath(groupID, "/users"), query), &payload); err != nil {
		return GroupMemberPage{}, err
	}
	nextCursor, isNextCursorValid := nextCursorOf(payload.NextPageCursor)
	if payload.Data == nil || len(*payload.Data) > groupMemberPageSize || !isNextCursorValid {
		return GroupMemberPage{}, invalidGroupData(endpoint)
	}
	page := GroupMemberPage{Members: make([]GroupMember, 0, len(*payload.Data)), NextCursor: nextCursor}
	for _, listedMember := range *payload.Data {
		if listedMember.User.UserID > 0 {
			page.Members = append(page.Members, GroupMember{User: listedMember.User.user(), Role: listedMember.Role.role()})
		}
	}
	return page, nil
}

func (service *Users) groupRoleMembers(ctx context.Context, accountID, version, groupID int64, role GroupRole, query url.Values) (GroupMemberPage, error) {
	const endpoint = "group-members"
	var payload struct {
		NextPageCursor *string            `json:"nextPageCursor"`
		Data           *[]listedGroupUser `json:"data"`
	}
	address := groupsAddress(groupPath(groupID, "/roles/"+strconv.FormatInt(role.RoleID, 10)+"/users"), query)
	if err := service.readGroupData(ctx, accountID, version, endpoint, address, &payload); err != nil {
		return GroupMemberPage{}, err
	}
	nextCursor, isNextCursorValid := nextCursorOf(payload.NextPageCursor)
	if payload.Data == nil || len(*payload.Data) > groupMemberPageSize || !isNextCursorValid {
		return GroupMemberPage{}, invalidGroupData(endpoint)
	}
	page := GroupMemberPage{Members: make([]GroupMember, 0, len(*payload.Data)), NextCursor: nextCursor}
	for _, listedUser := range *payload.Data {
		if listedUser.UserID > 0 {
			page.Members = append(page.Members, GroupMember{User: listedUser.user(), Role: role})
		}
	}
	return page, nil
}

// groupMemberListError explains a refusal, because a group can hide its
// member list from guests.
func groupMemberListError(err error, endpoint string) error {
	if remote, ok := errors.AsType[*roblox.Error](err); ok && remote.Kind == roblox.KindForbidden {
		return &roblox.Error{Kind: remote.Kind, Endpoint: endpoint, Status: remote.Status, RobloxCode: remote.RobloxCode, Message: "This group hides its member list.", Cause: err}
	}
	return err
}

func (service *Users) GroupJoinRequests(ctx context.Context, accountID, version, groupID int64, cursor string) (GroupJoinRequestPage, error) {
	const endpoint = "group-join-requests"
	if err := validateGroupCursor(cursor, endpoint); err != nil {
		return GroupJoinRequestPage{}, err
	}
	query := newestFirstPageQuery(groupMemberPageSize, cursor)
	var payload struct {
		NextPageCursor *string `json:"nextPageCursor"`
		Data           *[]struct {
			Requester listedGroupUser `json:"requester"`
			Created   string          `json:"created"`
		} `json:"data"`
	}
	if err := service.readGroupData(ctx, accountID, version, endpoint, groupsAddress(groupPath(groupID, "/join-requests"), query), &payload); err != nil {
		return GroupJoinRequestPage{}, err
	}
	nextCursor, isNextCursorValid := nextCursorOf(payload.NextPageCursor)
	if payload.Data == nil || len(*payload.Data) > groupMemberPageSize || !isNextCursorValid {
		return GroupJoinRequestPage{}, invalidGroupData(endpoint)
	}
	page := GroupJoinRequestPage{Requests: make([]GroupJoinRequest, 0, len(*payload.Data)), NextCursor: nextCursor}
	for _, listedRequest := range *payload.Data {
		if listedRequest.Requester.UserID > 0 {
			page.Requests = append(page.Requests, GroupJoinRequest{User: listedRequest.Requester.user(), RequestedAtMs: robloxTimeMs(listedRequest.Created)})
		}
	}
	return page, nil
}

func (service *Users) GroupSocialLinks(ctx context.Context, accountID, version, groupID int64) ([]SocialLink, error) {
	const endpoint = "group-social-links"
	var payload struct {
		Data *[]listedSocialLink `json:"data"`
	}
	if err := service.readGroupData(ctx, accountID, version, endpoint, groupsAddress(groupPath(groupID, "/social-links"), nil), &payload); err != nil {
		return nil, err
	}
	if payload.Data == nil {
		return nil, invalidGroupData(endpoint)
	}
	return socialLinksFromListed(*payload.Data), nil
}

// RelatedGroups lists the first allies or enemies of the group. TotalCount
// counts all of them, which can be more than the listed groups.
type RelatedGroups struct {
	Groups     []GroupSummary `json:"groups"`
	TotalCount int64          `json:"totalCount"`
}

// RelatedGroups reads the first allies or enemies of the group.
func (service *Users) RelatedGroups(ctx context.Context, accountID, version, groupID int64, relationship GroupRelationship) (RelatedGroups, error) {
	endpoint := "group-" + string(relationship)
	if relationship != GroupAllies && relationship != GroupEnemies {
		return RelatedGroups{}, invalidGroupData(endpoint)
	}
	var payload struct {
		TotalGroupCount int64          `json:"totalGroupCount"`
		RelatedGroups   *[]listedGroup `json:"relatedGroups"`
	}
	query := url.Values{"model.startRowIndex": {"0"}, "model.maxRows": {strconv.Itoa(groupRelationshipPageSize)}}
	if err := service.readGroupData(ctx, accountID, version, endpoint, groupsAddress(groupPath(groupID, "/relationships/"+string(relationship)), query), &payload); err != nil {
		return RelatedGroups{}, err
	}
	if payload.RelatedGroups == nil {
		return RelatedGroups{}, invalidGroupData(endpoint)
	}
	related := RelatedGroups{Groups: make([]GroupSummary, 0, len(*payload.RelatedGroups))}
	for _, listedGroup := range *payload.RelatedGroups {
		if listedGroup.ID > 0 {
			related.Groups = append(related.Groups, listedGroup.summary())
		}
	}
	related.TotalCount = max(payload.TotalGroupCount, int64(len(related.Groups)))
	return related, nil
}

// GroupCreatedAtMs reads when the group was created, which only the version 2
// groups API lists.
func (service *Users) GroupCreatedAtMs(ctx context.Context, accountID, version, groupID int64) (int64, error) {
	const endpoint = "group-created"
	var payload struct {
		Data *[]struct {
			ID      int64  `json:"id"`
			Created string `json:"created"`
		} `json:"data"`
	}
	query := url.Values{"groupIds": {strconv.FormatInt(groupID, 10)}}
	if err := service.readGroupData(ctx, accountID, version, endpoint, groupsAddress("/v2/groups", query), &payload); err != nil {
		return 0, err
	}
	if payload.Data == nil {
		return 0, invalidGroupData(endpoint)
	}
	for _, listedGroup := range *payload.Data {
		if listedGroup.ID == groupID {
			if createdAtMs := robloxTimeMs(listedGroup.Created); createdAtMs > 0 {
				return createdAtMs, nil
			}
		}
	}
	return 0, invalidGroupData(endpoint)
}

// GroupNameHistory lists the previous names of the group, newest first.
func (service *Users) GroupNameHistory(ctx context.Context, accountID, version, groupID int64) ([]GroupNameChange, error) {
	const endpoint = "group-name-history"
	var payload struct {
		Data *[]struct {
			Name    string `json:"name"`
			Created string `json:"created"`
		} `json:"data"`
	}
	query := newestFirstPageQuery(groupNameHistoryPageSize, "")
	if err := service.readGroupData(ctx, accountID, version, endpoint, groupsAddress(groupPath(groupID, "/name-history"), query), &payload); err != nil {
		return nil, err
	}
	if payload.Data == nil {
		return nil, invalidGroupData(endpoint)
	}
	nameChanges := make([]GroupNameChange, 0, len(*payload.Data))
	for _, listedChange := range *payload.Data {
		if name := boundedText(listedChange.Name, maxGroupNameLength); name != "" {
			nameChanges = append(nameChanges, GroupNameChange{Name: name, ChangedAtMs: robloxTimeMs(listedChange.Created)})
		}
	}
	return nameChanges, nil
}

// GroupFunds reads the Robux of the group, which Roblox shows only to members
// who may spend them.
func (service *Users) GroupFunds(ctx context.Context, accountID, version, groupID int64) (int64, error) {
	const endpoint = "group-funds"
	var payload struct {
		Robux *int64 `json:"robux"`
	}
	address := &url.URL{Scheme: "https", Host: "economy.roblox.com", Path: "/v1/groups/" + strconv.FormatInt(groupID, 10) + "/currency"}
	if err := service.readGroupData(ctx, accountID, version, endpoint, address, &payload); err != nil {
		return 0, err
	}
	if payload.Robux == nil || *payload.Robux < 0 {
		return 0, invalidGroupData(endpoint)
	}
	return *payload.Robux, nil
}

// GroupGames reads one page of every game of the group, newest first,
// including private games. The games API lists every game of a group to
// anyone with the All filter, and the develop API reports which ones are
// private. Verified on 2026-11-19.
func (service *Users) GroupGames(ctx context.Context, accountID, version, groupID int64, groupName, cursor string) (GroupGamePage, error) {
	const endpoint = "group-games"
	if err := validateGroupCursor(cursor, endpoint); err != nil {
		return GroupGamePage{}, err
	}
	query := newestFirstPageQuery(groupGamePageSize, cursor)
	query.Set("accessFilter", "All")
	var payload struct {
		NextPageCursor *string `json:"nextPageCursor"`
		Data           *[]struct {
			ID        int64  `json:"id"`
			Name      string `json:"name"`
			Updated   string `json:"updated"`
			Visits    int64  `json:"placeVisits"`
			RootPlace struct {
				ID int64 `json:"id"`
			} `json:"rootPlace"`
		} `json:"data"`
	}
	address := &url.URL{Scheme: "https", Host: "games.roblox.com", Path: "/v2/groups/" + strconv.FormatInt(groupID, 10) + "/games", RawQuery: query.Encode()}
	if err := service.readGroupData(ctx, accountID, version, endpoint, address, &payload); err != nil {
		return GroupGamePage{}, err
	}
	nextCursor, isNextCursorValid := nextCursorOf(payload.NextPageCursor)
	if payload.Data == nil || len(*payload.Data) > groupGamePageSize || !isNextCursorValid {
		return GroupGamePage{}, invalidGroupData(endpoint)
	}
	page := GroupGamePage{Games: make([]GroupGame, 0, len(*payload.Data)), NextCursor: nextCursor}
	universeIDs := make([]int64, 0, len(*payload.Data))
	for _, listedGame := range *payload.Data {
		if !games.ValidID(listedGame.ID) || !games.ValidID(listedGame.RootPlace.ID) {
			continue
		}
		universeIDs = append(universeIDs, listedGame.ID)
		page.Games = append(page.Games, GroupGame{
			Place: games.Place{
				PlaceID: listedGame.RootPlace.ID, UniverseID: listedGame.ID, Name: boundedText(listedGame.Name, maxGroupNameLength),
				CreatorID: groupID, CreatorName: groupName, CreatorType: "Group",
			},
			Visits: max(listedGame.Visits, 0), UpdatedAtMs: robloxTimeMs(listedGame.Updated),
		})
	}
	privateUniverseIDs, err := service.privateUniverseIDs(ctx, accountID, version, universeIDs)
	if err != nil {
		return GroupGamePage{}, err
	}
	for index := range page.Games {
		page.Games[index].IsPrivate = slices.Contains(privateUniverseIDs, page.Games[index].Place.UniverseID)
	}
	return page, nil
}

func (service *Users) privateUniverseIDs(ctx context.Context, accountID, version int64, universeIDs []int64) ([]int64, error) {
	const endpoint = "group-games-privacy"
	if len(universeIDs) == 0 {
		return nil, nil
	}
	query := url.Values{}
	for _, universeID := range universeIDs {
		query.Add("ids", strconv.FormatInt(universeID, 10))
	}
	var payload struct {
		Data *[]struct {
			ID          int64  `json:"id"`
			PrivacyType string `json:"privacyType"`
		} `json:"data"`
	}
	address := &url.URL{Scheme: "https", Host: "develop.roblox.com", Path: "/v1/universes/multiget", RawQuery: query.Encode()}
	if err := service.readGroupData(ctx, accountID, version, endpoint, address, &payload); err != nil {
		return nil, err
	}
	if payload.Data == nil {
		return nil, invalidGroupData(endpoint)
	}
	privateIDs := []int64{}
	for _, listedUniverse := range *payload.Data {
		if listedUniverse.PrivacyType == "Private" {
			privateIDs = append(privateIDs, listedUniverse.ID)
		}
	}
	return privateIDs, nil
}

// JoinGroup joins the group, or asks to join a group that accepts members by
// request. The membership tells which one happened.
func (service *Users) JoinGroup(ctx context.Context, accountID, version, groupID int64) error {
	_, err := service.writeAccount(ctx, accountID, version, "group-join", http.MethodPost, groupsAddress(groupPath(groupID, "/users"), nil).String(), map[string]any{})
	return err
}

// RemoveGroupMember removes a user from the group. It leaves the group when
// the user is the account itself.
func (service *Users) RemoveGroupMember(ctx context.Context, accountID, version, groupID, userID int64) error {
	_, err := service.writeAccount(ctx, accountID, version, "group-member-remove", http.MethodDelete, groupsAddress(groupPath(groupID, "/users/"+strconv.FormatInt(userID, 10)), nil).String(), nil)
	return err
}

func (service *Users) SetGroupMemberRole(ctx context.Context, accountID, version, groupID, userID, roleID int64) error {
	_, err := service.writeAccount(ctx, accountID, version, "group-member-role", http.MethodPatch, groupsAddress(groupPath(groupID, "/users/"+strconv.FormatInt(userID, 10)), nil).String(), map[string]int64{"roleId": roleID})
	return err
}

func (service *Users) SetPrimaryGroup(ctx context.Context, accountID, version, groupID int64) error {
	_, err := service.writeAccount(ctx, accountID, version, "group-primary", http.MethodPost, groupsAddress("/v1/user/groups/primary", nil).String(), map[string]int64{"groupId": groupID})
	return err
}

func (service *Users) RemovePrimaryGroup(ctx context.Context, accountID, version int64) error {
	_, err := service.writeAccount(ctx, accountID, version, "group-primary-remove", http.MethodDelete, groupsAddress("/v1/user/groups/primary", nil).String(), nil)
	return err
}

// PostGroupShout replaces the shout of the group. An empty message clears it.
func (service *Users) PostGroupShout(ctx context.Context, accountID, version, groupID int64, message string) error {
	_, err := service.writeAccount(ctx, accountID, version, "group-shout", http.MethodPatch, groupsAddress(groupPath(groupID, "/status"), nil).String(), map[string]string{"message": message})
	return err
}

func (service *Users) SetGroupDescription(ctx context.Context, accountID, version, groupID int64, description string) error {
	_, err := service.writeAccount(ctx, accountID, version, "group-description", http.MethodPatch, groupsAddress(groupPath(groupID, "/description"), nil).String(), map[string]string{"description": description})
	return err
}

func (service *Users) AnswerGroupJoinRequest(ctx context.Context, accountID, version, groupID, userID int64, isAccepted bool) error {
	method := http.MethodDelete
	if isAccepted {
		method = http.MethodPost
	}
	_, err := service.writeAccount(ctx, accountID, version, "group-join-request", method, groupsAddress(groupPath(groupID, "/join-requests/users/"+strconv.FormatInt(userID, 10)), nil).String(), nil)
	return err
}

// GroupVerificationLevel is the account verification that a user needs to
// join the group. Roblox sends it as a number from 0 to 3 in this order.
type GroupVerificationLevel string

const (
	// GroupVerificationNone needs no verification.
	GroupVerificationNone GroupVerificationLevel = "none"
	// GroupVerificationLow needs a verified phone, email, or ID.
	GroupVerificationLow GroupVerificationLevel = "low"
	// GroupVerificationMedium needs a verified ID, or both a verified phone and
	// a verified email.
	GroupVerificationMedium GroupVerificationLevel = "medium"
	// GroupVerificationHigh needs a verified ID.
	GroupVerificationHigh GroupVerificationLevel = "high"
)

// GroupSlowMode limits how often members post in the forums of the group.
// Roblox sends it as a number from 0 to 3 in this order.
type GroupSlowMode string

const (
	GroupSlowModeOff GroupSlowMode = "off"
	// GroupSlowModeSlow allows 1 post every 2 minutes and 2 comments a minute.
	GroupSlowModeSlow GroupSlowMode = "slow"
	// GroupSlowModeSlower allows 1 post every 5 minutes and 1 comment a minute.
	GroupSlowModeSlower GroupSlowMode = "slower"
	// GroupSlowModeSlowest allows 1 post every 10 minutes and 1 comment every
	// 2 minutes.
	GroupSlowModeSlowest GroupSlowMode = "slowest"
)

// GroupMinimumAccountAge is how many days old an account must be to join the
// group. Roblox offers only these ages.
type GroupMinimumAccountAge int

const (
	GroupMinimumAccountAgeAny        GroupMinimumAccountAge = 0
	GroupMinimumAccountAgeOneDay     GroupMinimumAccountAge = 1
	GroupMinimumAccountAgeThreeDays  GroupMinimumAccountAge = 3
	GroupMinimumAccountAgeSevenDays  GroupMinimumAccountAge = 7
	GroupMinimumAccountAgeThirtyDays GroupMinimumAccountAge = 30
	GroupMinimumAccountAgeNinetyDays GroupMinimumAccountAge = 90
)

// The settings API sends the verification level, the account age, and the
// slow mode as positions in these lists. Roblox announced the options in this
// order and the API accepts exactly as many values. Checked on 2026-11-27.
var (
	groupVerificationLevels = []GroupVerificationLevel{GroupVerificationNone, GroupVerificationLow, GroupVerificationMedium, GroupVerificationHigh}
	// Roblox calls the minimum account age accountTenureRequirement.
	groupMinimumAccountAges = []GroupMinimumAccountAge{GroupMinimumAccountAgeAny, GroupMinimumAccountAgeOneDay, GroupMinimumAccountAgeThreeDays, GroupMinimumAccountAgeSevenDays, GroupMinimumAccountAgeThirtyDays, GroupMinimumAccountAgeNinetyDays}
	groupSlowModes          = []GroupSlowMode{GroupSlowModeOff, GroupSlowModeSlow, GroupSlowModeSlower, GroupSlowModeSlowest}
)

// GroupSettings is what the settings API tells a member with the configure
// permission about a group. A nil field is one that Roblox left out.
type GroupSettings struct {
	IsApprovalRequired  bool                    `json:"isApprovalRequired"`
	AreEnemiesAllowed   bool                    `json:"areEnemiesAllowed"`
	AreFundsVisible     bool                    `json:"areFundsVisible"`
	AreGamesVisible     bool                    `json:"areGamesVisible"`
	IsMemberListVisible *bool                   `json:"isMemberListVisible"`
	VerificationLevel   *GroupVerificationLevel `json:"verificationLevel"`
	MinimumAccountAge   *GroupMinimumAccountAge `json:"minimumAccountAge"`
	SlowMode            *GroupSlowMode          `json:"slowMode"`
	IsNameChangeEnabled bool                    `json:"isNameChangeEnabled"`
	// IsRoleAssignedOnJoin tells whether a new member gets the lowest role at
	// once. Roblox sends the opposite as isAutoAssignRoleDisabled.
	IsRoleAssignedOnJoin *bool `json:"isRoleAssignedOnJoin"`
	// CommunityTier is the tier that Roblox gives the group, or nil. Roblox
	// calls the group a community.
	CommunityTier          *int  `json:"communityTier"`
	CommunityTierUpdatedMs int64 `json:"communityTierUpdatedMs"`
}

// GroupSettingsChange lists the group settings to change. A nil field keeps
// its value.
type GroupSettingsChange struct {
	IsApprovalRequired  *bool                   `json:"isApprovalRequired"`
	AreEnemiesAllowed   *bool                   `json:"areEnemiesAllowed"`
	AreFundsVisible     *bool                   `json:"areFundsVisible"`
	AreGamesVisible     *bool                   `json:"areGamesVisible"`
	IsMemberListVisible *bool                   `json:"isMemberListVisible"`
	VerificationLevel   *GroupVerificationLevel `json:"verificationLevel"`
	MinimumAccountAge   *GroupMinimumAccountAge `json:"minimumAccountAge"`
	SlowMode            *GroupSlowMode          `json:"slowMode"`
}

// groupSettingsPayload maps the group settings to the names that Roblox
// uses: areGroupFundsVisible, areGroupGamesVisible,
// isMemberListVisibleToPublic, and accountTenureRequirement for the account
// age.
type groupSettingsPayload struct {
	IsApprovalRequired          *bool `json:"isApprovalRequired,omitempty"`
	AreEnemiesAllowed           *bool `json:"areEnemiesAllowed,omitempty"`
	AreGroupFundsVisible        *bool `json:"areGroupFundsVisible,omitempty"`
	AreGroupGamesVisible        *bool `json:"areGroupGamesVisible,omitempty"`
	IsMemberListVisibleToPublic *bool `json:"isMemberListVisibleToPublic,omitempty"`
	VerificationLevel           *int  `json:"verificationLevel,omitempty"`
	AccountTenureRequirement    *int  `json:"accountTenureRequirement,omitempty"`
	Slowmode                    *int  `json:"slowmode,omitempty"`
}

// listedOption returns the option at the position that Roblox sent, or nil
// for a missing or unknown position.
func listedOption[Option any](options []Option, position *int) *Option {
	if position == nil || *position < 0 || *position >= len(options) {
		return nil
	}
	return &options[*position]
}

// optionPosition returns the position of the option that Roblox expects, or
// false for an unknown option.
func optionPosition[Option comparable](options []Option, option *Option) (*int, bool) {
	if option == nil {
		return nil, true
	}
	position := slices.Index(options, *option)
	return &position, position >= 0
}

func (service *Users) GroupSettings(ctx context.Context, accountID, version, groupID int64) (GroupSettings, error) {
	const endpoint = "group-settings"
	var payload struct {
		groupSettingsPayload

		IsGroupNameChangeEnabled bool  `json:"isGroupNameChangeEnabled"`
		IsAutoAssignRoleDisabled *bool `json:"isAutoAssignRoleDisabled"`
		CommunityTier            *struct {
			CurrentTier     *int   `json:"currentTier"`
			TierUpdatedTime string `json:"tierUpdatedTime"`
		} `json:"communityTier"` // Roblox calls the group a community.
	}
	if err := service.readGroupData(ctx, accountID, version, endpoint, groupsAddress(groupPath(groupID, "/settings"), nil), &payload); err != nil {
		return GroupSettings{}, err
	}
	if payload.IsApprovalRequired == nil || payload.AreEnemiesAllowed == nil || payload.AreGroupFundsVisible == nil || payload.AreGroupGamesVisible == nil {
		return GroupSettings{}, invalidGroupData(endpoint)
	}
	settings := GroupSettings{
		IsApprovalRequired: *payload.IsApprovalRequired, AreEnemiesAllowed: *payload.AreEnemiesAllowed,
		AreFundsVisible: *payload.AreGroupFundsVisible, AreGamesVisible: *payload.AreGroupGamesVisible,
		IsMemberListVisible: payload.IsMemberListVisibleToPublic,
		VerificationLevel:   listedOption(groupVerificationLevels, payload.VerificationLevel),
		MinimumAccountAge:   listedOption(groupMinimumAccountAges, payload.AccountTenureRequirement),
		SlowMode:            listedOption(groupSlowModes, payload.Slowmode),
		IsNameChangeEnabled: payload.IsGroupNameChangeEnabled,
	}
	if payload.IsAutoAssignRoleDisabled != nil {
		isRoleAssignedOnJoin := !*payload.IsAutoAssignRoleDisabled
		settings.IsRoleAssignedOnJoin = &isRoleAssignedOnJoin
	}
	if payload.CommunityTier != nil && payload.CommunityTier.CurrentTier != nil {
		settings.CommunityTier = payload.CommunityTier.CurrentTier
		settings.CommunityTierUpdatedMs = robloxTimeMs(payload.CommunityTier.TierUpdatedTime)
	}
	return settings, nil
}

// UpdateGroupSettings changes the settings that the change names. Roblox
// keeps a setting that the request leaves out.
func (service *Users) UpdateGroupSettings(ctx context.Context, accountID, version, groupID int64, change GroupSettingsChange) error {
	const endpoint = "group-settings-update"
	payload := groupSettingsPayload{
		IsApprovalRequired: change.IsApprovalRequired, AreEnemiesAllowed: change.AreEnemiesAllowed,
		AreGroupFundsVisible: change.AreFundsVisible, AreGroupGamesVisible: change.AreGamesVisible,
		IsMemberListVisibleToPublic: change.IsMemberListVisible,
	}
	var isVerificationValid, isAccountAgeValid, isSlowModeValid bool
	payload.VerificationLevel, isVerificationValid = optionPosition(groupVerificationLevels, change.VerificationLevel)
	payload.AccountTenureRequirement, isAccountAgeValid = optionPosition(groupMinimumAccountAges, change.MinimumAccountAge)
	payload.Slowmode, isSlowModeValid = optionPosition(groupSlowModes, change.SlowMode)
	if !isVerificationValid || !isAccountAgeValid || !isSlowModeValid {
		return &roblox.Error{Kind: roblox.KindProtocol, Endpoint: endpoint, Message: "Select one of the listed options."}
	}
	_, err := service.writeAccount(ctx, accountID, version, endpoint, http.MethodPatch, groupsAddress(groupPath(groupID, "/settings"), nil).String(), payload)
	return err
}

// groupForumPageSize is the most forum categories that Roblox lists in a
// page. It refuses 50 and 100.
const groupForumPageSize = 25

// GroupForumCategory is a category of the forums of a group, in which the
// members post.
type GroupForumCategory struct {
	Name string `json:"name"`
}

// GroupForumCategories lists the forum categories of the group that Roblox
// has not archived. Roblox lists them only to a signed-in account. Verified
// on 2026-12-11.
func (service *Users) GroupForumCategories(ctx context.Context, accountID, version, groupID int64) ([]GroupForumCategory, error) {
	const endpoint = "group-forums"
	var payload struct {
		Data *[]struct {
			Name       string  `json:"name"`
			ArchivedAt *string `json:"archivedAt"`
		} `json:"data"`
	}
	query := url.Values{"limit": {strconv.Itoa(groupForumPageSize)}}
	if err := service.readGroupData(ctx, accountID, version, endpoint, groupsAddress(groupPath(groupID, "/forums"), query), &payload); err != nil {
		return nil, err
	}
	if payload.Data == nil || len(*payload.Data) > groupForumPageSize {
		return nil, invalidGroupData(endpoint)
	}
	categories := make([]GroupForumCategory, 0, len(*payload.Data))
	for _, listedCategory := range *payload.Data {
		if name := boundedText(listedCategory.Name, maxGroupNameLength); name != "" && listedCategory.ArchivedAt == nil {
			categories = append(categories, GroupForumCategory{Name: name})
		}
	}
	return categories, nil
}

// GroupNameChangeRules is what Roblox charges to rename a group, and how long
// the owner then waits to rename it again.
type GroupNameChangeRules struct {
	CostInRobux  int64 `json:"costInRobux"`
	CooldownDays int64 `json:"cooldownDays"`
}

// GroupNameChangeRules reads the rename rules from the group configuration
// metadata. Verified on 2026-12-11.
func (service *Users) GroupNameChangeRules(ctx context.Context, accountID, version int64) (GroupNameChangeRules, error) {
	const endpoint = "group-configuration"
	var payload struct {
		GroupNameChangeConfiguration *struct {
			Cost           *int64 `json:"cost"`
			CooldownInDays *int64 `json:"cooldownInDays"`
		} `json:"groupNameChangeConfiguration"`
	}
	if err := service.readGroupData(ctx, accountID, version, endpoint, groupsAddress("/v1/groups/configuration/metadata", nil), &payload); err != nil {
		return GroupNameChangeRules{}, err
	}
	rules := payload.GroupNameChangeConfiguration
	if rules == nil || rules.Cost == nil || rules.CooldownInDays == nil || *rules.Cost < 0 || *rules.CooldownInDays < 0 {
		return GroupNameChangeRules{}, invalidGroupData(endpoint)
	}
	return GroupNameChangeRules{CostInRobux: *rules.Cost, CooldownDays: *rules.CooldownInDays}, nil
}
