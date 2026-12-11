package appservice

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/sleaze5/RobloxAccountManager/internal/roblox"
	robloxservices "github.com/sleaze5/RobloxAccountManager/internal/roblox/services"
)

// GroupSource names a part of a group profile that can fail without failing
// the profile.
type GroupSource string

const (
	GroupSourceRoles         GroupSource = "roles"
	GroupSourceSocialLinks   GroupSource = "socialLinks"
	GroupSourceAllies        GroupSource = "allies"
	GroupSourceEnemies       GroupSource = "enemies"
	GroupSourcePreviousNames GroupSource = "previousNames"
	GroupSourceAnnouncement  GroupSource = "announcement"
	GroupSourceCreated       GroupSource = "created"
	GroupSourceFunds         GroupSource = "funds"
	GroupSourceSettings      GroupSource = "settings"
	GroupSourceForums        GroupSource = "forums"
)

type UserGroupList struct {
	Groups []robloxservices.UserGroup `json:"groups"`
	// PrimaryGroupID is 0 when the user has no primary group.
	PrimaryGroupID int64 `json:"primaryGroupId"`
}

// GroupProfile is everything that the group page shows at first.
type GroupProfile struct {
	Details     robloxservices.GroupDetails    `json:"details"`
	Membership  robloxservices.GroupMembership `json:"membership"`
	Roles       []robloxservices.GroupRole     `json:"roles"`
	SocialLinks []robloxservices.SocialLink    `json:"socialLinks"`
	Allies      []robloxservices.GroupSummary  `json:"allies"`
	Enemies     []robloxservices.GroupSummary  `json:"enemies"`
	// AllyCount and EnemyCount count all the allies and enemies, which can be
	// more than the listed ones.
	AllyCount  int64 `json:"allyCount"`
	EnemyCount int64 `json:"enemyCount"`
	// CreatedAtMs is 0 when its read failed.
	CreatedAtMs   int64                            `json:"createdAtMs"`
	PreviousNames []robloxservices.GroupNameChange `json:"previousNames"`
	// Announcement is nil when the group has none.
	Announcement *robloxservices.GroupAnnouncement `json:"announcement"`
	// FundsInRobux is nil when the account may not see the funds.
	FundsInRobux *int64 `json:"fundsInRobux"`
	// Settings is nil when the account may not configure the group.
	Settings *robloxservices.GroupSettings `json:"settings"`
	// NameChangeRules is nil when the account may not configure the group or
	// their read failed.
	NameChangeRules *robloxservices.GroupNameChangeRules `json:"nameChangeRules"`
	// Forums lists the forums that Roblox has not archived.
	Forums []robloxservices.GroupForumCategory `json:"forums"`
	// Unavailable lists the parts whose read failed.
	Unavailable []GroupSource `json:"unavailable"`
}

func (service *Service) groupLogger(operation string, accountID int64) *slog.Logger {
	return service.logs.Module("application.groups").With("operation", operation, "account_id", accountID)
}

// GetUserGroups lists the groups of a user, as the account sees them, with
// their icons.
func (service *Service) GetUserGroups(ctx context.Context, accountID, userID int64) (UserGroupList, error) {
	const operation = "groups-user"
	ctx, version, done, err := service.beginAccountSession(ctx, accountID, operation)
	if err != nil {
		return UserGroupList{}, err
	}
	defer done()
	logger := service.groupLogger(operation, accountID)
	list := UserGroupList{}
	reads := []accountRead{
		applyRead("groups", func() ([]robloxservices.UserGroup, error) {
			return service.users.UserGroups(ctx, accountID, version, userID)
		}, func(groups []robloxservices.UserGroup) { list.Groups = groups }),
		applyRead("primary", func() (*robloxservices.UserPrimaryGroup, error) {
			return service.users.PrimaryGroup(ctx, accountID, version, userID)
		}, func(primaryGroup *robloxservices.UserPrimaryGroup) {
			if primaryGroup != nil {
				list.PrimaryGroupID = primaryGroup.ID
			}
		}),
	}
	unavailable, err := service.runAccountReads(ctx, accountID, version, operation, logger, reads)
	if err != nil {
		return UserGroupList{}, err
	}
	if slices.Contains(unavailable, "groups") {
		return UserGroupList{}, &roblox.Error{Kind: roblox.KindProtocol, Endpoint: operation, Message: "Could not load the groups. Try again."}
	}
	summaries := make([]*robloxservices.GroupSummary, len(list.Groups))
	for index := range list.Groups {
		summaries[index] = &list.Groups[index].Group
	}
	service.addGroupIcons(ctx, summaries, logger)
	return list, nil
}

// ListPendingGroups lists the groups that the account asked to join, with
// their icons.
func (service *Service) ListPendingGroups(ctx context.Context, accountID int64) ([]robloxservices.GroupSummary, error) {
	const operation = "groups-pending"
	ctx, version, done, err := service.beginAccountSession(ctx, accountID, operation)
	if err != nil {
		return nil, err
	}
	defer done()
	logger := service.groupLogger(operation, accountID)
	pendingGroups, err := service.users.PendingGroups(ctx, accountID, version)
	if err != nil {
		logger.WarnContext(ctx, "could not list the pending groups", "error", err)
		return nil, err
	}
	summaries := make([]*robloxservices.GroupSummary, len(pendingGroups))
	for index := range pendingGroups {
		summaries[index] = &pendingGroups[index]
	}
	service.addGroupIcons(ctx, summaries, logger)
	return pendingGroups, nil
}

func (service *Service) SearchGroups(ctx context.Context, accountID int64, keyword, cursor string) (robloxservices.GroupSearchPage, error) {
	const operation = "groups-search"
	ctx, version, done, err := service.beginAccountSession(ctx, accountID, operation)
	if err != nil {
		return robloxservices.GroupSearchPage{}, err
	}
	defer done()
	logger := service.groupLogger(operation, accountID)
	page, err := service.searchGroupsByKeywordOrID(ctx, accountID, version, keyword, cursor)
	if err != nil {
		logger.WarnContext(ctx, "could not search the groups", "error", err)
		return robloxservices.GroupSearchPage{}, err
	}
	summaries := make([]*robloxservices.GroupSummary, len(page.Groups))
	for index := range page.Groups {
		summaries[index] = &page.Groups[index]
	}
	service.addGroupIcons(ctx, summaries, logger)
	return page, nil
}

// searchGroupsByKeywordOrID finds groups by name, or the one group that a
// keyword such as id:1234 names, which has no further pages.
func (service *Service) searchGroupsByKeywordOrID(ctx context.Context, accountID, version int64, keyword, cursor string) (robloxservices.GroupSearchPage, error) {
	match := idSearchKeyword.FindStringSubmatch(strings.TrimSpace(keyword))
	if match == nil {
		return service.users.SearchGroups(ctx, accountID, version, keyword, cursor)
	}
	page := robloxservices.GroupSearchPage{Groups: []robloxservices.GroupSummary{}}
	groupID, err := strconv.ParseInt(match[1], 10, 64)
	if err != nil {
		return robloxservices.GroupSearchPage{}, fmt.Errorf("parse group id: %w", err)
	}
	if groupID <= 0 {
		return page, nil
	}
	summary, isFound, err := service.users.GroupSummaryByID(ctx, accountID, version, groupID)
	if err != nil {
		return robloxservices.GroupSearchPage{}, err
	}
	if isFound {
		page.Groups = append(page.Groups, summary)
	}
	return page, nil
}

// GetGroupProfile reads the details of the group, how the account belongs
// to it, and the parts that the group page shows at first. The details and
// the membership must load, and the other parts are listed in Unavailable
// when they fail.
func (service *Service) GetGroupProfile(ctx context.Context, accountID, groupID int64) (GroupProfile, error) {
	const operation = "group-profile"
	ctx, version, done, err := service.beginAccountSession(ctx, accountID, operation)
	if err != nil {
		return GroupProfile{}, err
	}
	defer done()
	logger := service.groupLogger(operation, accountID).With("group_id", groupID)
	users := service.users
	profile := GroupProfile{Roles: []robloxservices.GroupRole{}, SocialLinks: []robloxservices.SocialLink{}, Allies: []robloxservices.GroupSummary{}, Enemies: []robloxservices.GroupSummary{}, PreviousNames: []robloxservices.GroupNameChange{}, Forums: []robloxservices.GroupForumCategory{}}
	reads := []accountRead{
		applyRead("details", func() (robloxservices.GroupDetails, error) {
			return users.GroupDetails(ctx, accountID, version, groupID)
		}, func(details robloxservices.GroupDetails) { profile.Details = details }),
		applyRead("membership", func() (robloxservices.GroupMembership, error) {
			return users.GroupMembership(ctx, accountID, version, groupID)
		}, func(membership robloxservices.GroupMembership) { profile.Membership = membership }),
		applyRead(string(GroupSourceRoles), func() ([]robloxservices.GroupRole, error) { return users.GroupRoles(ctx, accountID, version, groupID) }, func(roles []robloxservices.GroupRole) { profile.Roles = roles }),
		applyRead(string(GroupSourceSocialLinks), func() ([]robloxservices.SocialLink, error) {
			return users.GroupSocialLinks(ctx, accountID, version, groupID)
		}, func(links []robloxservices.SocialLink) { profile.SocialLinks = links }),
		applyRead(string(GroupSourceAllies), func() (robloxservices.RelatedGroups, error) {
			return users.RelatedGroups(ctx, accountID, version, groupID, robloxservices.GroupAllies)
		}, func(allies robloxservices.RelatedGroups) {
			profile.Allies, profile.AllyCount = allies.Groups, allies.TotalCount
		}),
		applyRead(string(GroupSourceEnemies), func() (robloxservices.RelatedGroups, error) {
			return users.RelatedGroups(ctx, accountID, version, groupID, robloxservices.GroupEnemies)
		}, func(enemies robloxservices.RelatedGroups) {
			profile.Enemies, profile.EnemyCount = enemies.Groups, enemies.TotalCount
		}),
		applyRead(string(GroupSourceCreated), func() (int64, error) {
			return users.GroupCreatedAtMs(ctx, accountID, version, groupID)
		}, func(createdAtMs int64) { profile.CreatedAtMs = createdAtMs }),
		applyRead(string(GroupSourcePreviousNames), func() ([]robloxservices.GroupNameChange, error) {
			return users.GroupNameHistory(ctx, accountID, version, groupID)
		}, func(nameChanges []robloxservices.GroupNameChange) { profile.PreviousNames = nameChanges }),
		applyRead(string(GroupSourceAnnouncement), func() (*robloxservices.GroupAnnouncement, error) {
			return users.GroupAnnouncement(ctx, accountID, version, groupID)
		}, func(announcement *robloxservices.GroupAnnouncement) { profile.Announcement = announcement }),
		applyRead(string(GroupSourceForums), func() ([]robloxservices.GroupForumCategory, error) {
			return users.GroupForumCategories(ctx, accountID, version, groupID)
		}, func(categories []robloxservices.GroupForumCategory) { profile.Forums = categories }),
	}
	unavailable, err := service.runAccountReads(ctx, accountID, version, operation, logger, reads)
	if err != nil {
		return GroupProfile{}, err
	}
	if slices.Contains(unavailable, "details") || slices.Contains(unavailable, "membership") {
		return GroupProfile{}, &roblox.Error{Kind: roblox.KindProtocol, Endpoint: operation, Message: "Could not load the group. Try again."}
	}
	profile.Unavailable = make([]GroupSource, len(unavailable))
	for index, source := range unavailable {
		profile.Unavailable[index] = GroupSource(source)
	}
	// Roblox shows the funds only to members who may spend them.
	if profile.Membership.Permissions.CanSpendFunds {
		funds, err := users.GroupFunds(ctx, accountID, version, groupID)
		if err != nil {
			logger.WarnContext(ctx, "group funds unavailable", "error", err)
			profile.Unavailable = append(profile.Unavailable, GroupSourceFunds)
		} else {
			profile.FundsInRobux = &funds
		}
	}
	// Roblox shows the settings only to members who may configure the group.
	if profile.Membership.Permissions.CanConfigure {
		settings, err := users.GroupSettings(ctx, accountID, version, groupID)
		if err != nil {
			logger.WarnContext(ctx, "group settings unavailable", "error", err)
			profile.Unavailable = append(profile.Unavailable, GroupSourceSettings)
		} else {
			profile.Settings = &settings
		}
		// The rules are a detail of the name changes, which show without them.
		if rules, err := users.GroupNameChangeRules(ctx, accountID, version); err != nil {
			logger.WarnContext(ctx, "group name change rules unavailable", "error", err)
		} else {
			profile.NameChangeRules = &rules
		}
	}
	summaries := []*robloxservices.GroupSummary{&profile.Details.Group}
	for index := range profile.Allies {
		summaries = append(summaries, &profile.Allies[index])
	}
	for index := range profile.Enemies {
		summaries = append(summaries, &profile.Enemies[index])
	}
	service.addGroupIcons(ctx, summaries, logger)
	service.addAnnouncementImage(ctx, profile.Announcement, logger)
	return profile, nil
}

// addAnnouncementImage renders the image of the announcement. Without it, the
// announcement still shows its text.
func (service *Service) addAnnouncementImage(ctx context.Context, announcement *robloxservices.GroupAnnouncement, logger *slog.Logger) {
	if announcement == nil || announcement.ImageAssetID <= 0 {
		return
	}
	target := robloxservices.ThumbnailTarget{Type: "Asset", TargetID: announcement.ImageAssetID}
	images, err := service.thumbnails.Images(ctx, []robloxservices.ThumbnailTarget{target}, robloxservices.WideThumbnailSize)
	if err != nil {
		logger.WarnContext(ctx, "group announcement image unavailable", "error", err)
		return
	}
	announcement.ImageURL = images[target]
}

type GroupIconView struct {
	GroupID  int64  `json:"groupId"`
	ImageURL string `json:"imageUrl"`
}

// GetGroupIcons reads the icons of the groups that other pages name, such as
// the group that created an item. A group without an icon is left out.
func (service *Service) GetGroupIcons(ctx context.Context, groupIDs []int64) ([]GroupIconView, error) {
	targets := make([]robloxservices.ThumbnailTarget, len(groupIDs))
	for index, groupID := range groupIDs {
		targets[index] = robloxservices.ThumbnailTarget{Type: "GroupIcon", TargetID: groupID}
	}
	images, err := service.thumbnails.Images(ctx, targets, robloxservices.SmallThumbnailSize)
	if err != nil {
		service.logs.Module("application.groups").WarnContext(ctx, "group icons unavailable", "operation", "group-icons", "groups", len(groupIDs), "error", err)
		return nil, err
	}
	icons := make([]GroupIconView, 0, len(groupIDs))
	for index, groupID := range groupIDs {
		if imageURL := images[targets[index]]; imageURL != "" {
			icons = append(icons, GroupIconView{GroupID: groupID, ImageURL: imageURL})
		}
	}
	return icons, nil
}

// addGroupIcons adds the icon of each group. A missing icon leaves the group
// without it.
func (service *Service) addGroupIcons(ctx context.Context, summaries []*robloxservices.GroupSummary, logger *slog.Logger) {
	if len(summaries) == 0 {
		return
	}
	targets := make([]robloxservices.ThumbnailTarget, len(summaries))
	for index, summary := range summaries {
		targets[index] = robloxservices.ThumbnailTarget{Type: "GroupIcon", TargetID: summary.GroupID}
	}
	images, err := service.thumbnails.Images(ctx, targets, robloxservices.SmallThumbnailSize)
	if err != nil {
		logger.WarnContext(ctx, "group icons unavailable", "error", err)
	}
	for index, summary := range summaries {
		summary.IconURL = images[targets[index]]
	}
}

// GetGroupMembers reads one page of the members of the group, or of one role
// when role is not nil.
func (service *Service) GetGroupMembers(ctx context.Context, accountID, groupID int64, role *robloxservices.GroupRole, cursor string) (robloxservices.GroupMemberPage, error) {
	const operation = "group-members"
	ctx, version, done, err := service.beginAccountSession(ctx, accountID, operation)
	if err != nil {
		return robloxservices.GroupMemberPage{}, err
	}
	defer done()
	page, err := service.users.GroupMembers(ctx, accountID, version, groupID, role, cursor)
	if err != nil {
		service.groupLogger(operation, accountID).WarnContext(ctx, "group members unavailable", "group_id", groupID, "error", err)
		return robloxservices.GroupMemberPage{}, err
	}
	return page, nil
}

func (service *Service) GetGroupJoinRequests(ctx context.Context, accountID, groupID int64, cursor string) (robloxservices.GroupJoinRequestPage, error) {
	const operation = "group-join-requests"
	ctx, version, done, err := service.beginAccountSession(ctx, accountID, operation)
	if err != nil {
		return robloxservices.GroupJoinRequestPage{}, err
	}
	defer done()
	page, err := service.users.GroupJoinRequests(ctx, accountID, version, groupID, cursor)
	if err != nil {
		service.groupLogger(operation, accountID).WarnContext(ctx, "group join requests unavailable", "group_id", groupID, "error", err)
		return robloxservices.GroupJoinRequestPage{}, err
	}
	return page, nil
}

// GetGroupGames reads one page of every game of the group, private games
// included, with their icons.
func (service *Service) GetGroupGames(ctx context.Context, accountID, groupID int64, groupName, cursor string) (robloxservices.GroupGamePage, error) {
	const operation = "group-games"
	ctx, version, done, err := service.beginAccountSession(ctx, accountID, operation)
	if err != nil {
		return robloxservices.GroupGamePage{}, err
	}
	defer done()
	logger := service.groupLogger(operation, accountID).With("group_id", groupID)
	page, err := service.users.GroupGames(ctx, accountID, version, groupID, groupName, cursor)
	if err != nil {
		logger.WarnContext(ctx, "group games unavailable", "error", err)
		return robloxservices.GroupGamePage{}, err
	}
	targets := make([]robloxservices.ThumbnailTarget, len(page.Games))
	for index, game := range page.Games {
		targets[index] = robloxservices.ThumbnailTarget{Type: "GameIcon", TargetID: game.Place.UniverseID}
	}
	images, err := service.thumbnails.Images(ctx, targets, robloxservices.SmallThumbnailSize)
	if err != nil {
		logger.WarnContext(ctx, "group game icons unavailable", "error", err)
	}
	for index := range page.Games {
		page.Games[index].Place.IconURL = images[targets[index]]
	}
	return page, nil
}

func (service *Service) JoinGroup(ctx context.Context, accountID, groupID int64) error {
	return service.editAccount(ctx, accountID, "group-join", "Roblox did not let this account join the group.", func(ctx context.Context, version int64) error {
		return service.users.JoinGroup(ctx, accountID, version, groupID)
	})
}

func (service *Service) LeaveGroup(ctx context.Context, accountID, groupID int64) error {
	account, err := service.accountRepository.GetView(ctx, accountID)
	if err != nil {
		return mapRepositoryError(err)
	}
	return service.editAccount(ctx, accountID, "group-leave", "Roblox did not let this account leave the group. The owner cannot leave.", func(ctx context.Context, version int64) error {
		return service.users.RemoveGroupMember(ctx, accountID, version, groupID, account.RobloxUserID)
	})
}

func (service *Service) SetPrimaryGroup(ctx context.Context, accountID, groupID int64) error {
	return service.editAccount(ctx, accountID, "group-primary", "Only a member can make the group primary.", func(ctx context.Context, version int64) error {
		return service.users.SetPrimaryGroup(ctx, accountID, version, groupID)
	})
}

func (service *Service) RemovePrimaryGroup(ctx context.Context, accountID int64) error {
	return service.editAccount(ctx, accountID, "group-primary-remove", "", func(ctx context.Context, version int64) error {
		return service.users.RemovePrimaryGroup(ctx, accountID, version)
	})
}

// PostGroupShout replaces the shout of the group and returns the saved text.
// An empty message clears the shout.
func (service *Service) PostGroupShout(ctx context.Context, accountID, groupID int64, message string) (string, error) {
	const operation = "group-shout"
	message = strings.TrimSpace(message)
	if utf8.RuneCountInString(message) > robloxservices.MaxGroupShoutLength || !utf8.ValidString(message) {
		return "", accountEditError(operation, fmt.Sprintf("Shorten the shout to %d characters or fewer.", robloxservices.MaxGroupShoutLength))
	}
	err := service.editAccount(ctx, accountID, operation, "This role cannot post the group shout.", func(ctx context.Context, version int64) error {
		return service.users.PostGroupShout(ctx, accountID, version, groupID, message)
	})
	return message, err
}

// SetGroupDescription saves the description of the group and returns the
// saved text.
func (service *Service) SetGroupDescription(ctx context.Context, accountID, groupID int64, description string) (string, error) {
	const operation = "group-description"
	description = strings.TrimSpace(description)
	if utf8.RuneCountInString(description) > robloxservices.MaxGroupDescriptionLength || !utf8.ValidString(description) {
		return "", accountEditError(operation, fmt.Sprintf("Shorten the description to %d characters or fewer.", robloxservices.MaxGroupDescriptionLength))
	}
	err := service.editAccount(ctx, accountID, operation, "This role cannot change the group description.", func(ctx context.Context, version int64) error {
		return service.users.SetGroupDescription(ctx, accountID, version, groupID, description)
	})
	return description, err
}

func (service *Service) SetGroupMemberRole(ctx context.Context, accountID, groupID, userID, roleID int64) error {
	return service.editAccount(ctx, accountID, "group-member-role", "This role cannot give that role.", func(ctx context.Context, version int64) error {
		return service.users.SetGroupMemberRole(ctx, accountID, version, groupID, userID, roleID)
	})
}

func (service *Service) RemoveGroupMember(ctx context.Context, accountID, groupID, userID int64) error {
	return service.editAccount(ctx, accountID, "group-member-remove", "This role cannot remove that member.", func(ctx context.Context, version int64) error {
		return service.users.RemoveGroupMember(ctx, accountID, version, groupID, userID)
	})
}

func (service *Service) AnswerGroupJoinRequest(ctx context.Context, accountID, groupID, userID int64, isAccepted bool) error {
	return service.editAccount(ctx, accountID, "group-join-request", "This role cannot answer join requests.", func(ctx context.Context, version int64) error {
		return service.users.AnswerGroupJoinRequest(ctx, accountID, version, groupID, userID, isAccepted)
	})
}

func (service *Service) SaveGroupSettings(ctx context.Context, accountID, groupID int64, change robloxservices.GroupSettingsChange) error {
	return service.editAccount(ctx, accountID, "group-settings-update", "This role cannot change the group settings.", func(ctx context.Context, version int64) error {
		return service.users.UpdateGroupSettings(ctx, accountID, version, groupID, change)
	})
}
