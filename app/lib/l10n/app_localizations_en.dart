// ignore: unused_import
import 'package:intl/intl.dart' as intl;

import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for English (`en`).
class AppLocalizationsEn extends AppLocalizations {
  AppLocalizationsEn([String locale = 'en']) : super(locale);

  @override
  String get appName => 'Amal Muhasabah';

  @override
  String get panelName => 'Control panel';

  @override
  String get signInTitle => 'Bring your account to this computer';

  @override
  String get signInBody =>
      'Type the 12 words you wrote down when you joined, with spaces between them. They stay in this computer\'s keychain and are never sent.';

  @override
  String get serverAddress => 'Server address';

  @override
  String get serverHint => 'https://jamaat.example.org';

  @override
  String get words => '12 words';

  @override
  String get signIn => 'Sign in';

  @override
  String get linkLater =>
      'Linking with your phone by a QR code comes in a later version.';

  @override
  String get errCount => 'Type exactly 12 words.';

  @override
  String errWord(String word) {
    return '\"$word\" is not one of the words. Check its spelling.';
  }

  @override
  String get errChecksum => 'The words don\'t match. Check each word again.';

  @override
  String get errAddress => 'Use the server\'s https address.';

  @override
  String get errNoAccount => 'This server has no account for these words.';

  @override
  String get errOffline =>
      'No internet connection. Try again when you\'re connected.';

  @override
  String get errForbidden => 'You don\'t have permission for this.';

  @override
  String get errLastOwner => 'The platform must keep at least one Owner.';

  @override
  String get errNotFound => 'Not found. It may have been removed.';

  @override
  String get errInvalid => 'A value is missing or too long.';

  @override
  String get errRateLimited => 'Too many tries. Try again in a minute.';

  @override
  String get errOther => 'Something went wrong. Try again in a moment.';

  @override
  String get retry => 'Try again';

  @override
  String get cancel => 'Cancel';

  @override
  String get save => 'Save';

  @override
  String get saved => 'Saved';

  @override
  String get navOverview => 'Overview';

  @override
  String get navTree => 'Group tree';

  @override
  String get navReports => 'Reports';

  @override
  String get navPeople => 'People and roles';

  @override
  String get navEcosystem => 'Platform settings';

  @override
  String get navAudit => 'Safety and audit';

  @override
  String get signOut => 'Sign out of this computer';

  @override
  String get signOutBody =>
      'Your words are removed from this computer. Your account and groups stay; sign in again with the 12 words.';

  @override
  String get roleOwner => 'Owner';

  @override
  String get roleDeputy => 'Deputy';

  @override
  String get roleMember => 'Member';

  @override
  String get notStaffTitle => 'The control panel is for Owners and Deputies';

  @override
  String get notStaffBody =>
      'Your account holds neither role on this server. Use the phone app for your groups.';

  @override
  String get statGroups => 'Groups';

  @override
  String get statMembers => 'Memberships';

  @override
  String get statPaused => 'Paused';

  @override
  String get statStaff => 'Owners and Deputies';

  @override
  String get overviewWeek => 'Last 7 days, whole platform';

  @override
  String get overviewTopGroups => 'Main groups this week';

  @override
  String get noActivity => 'No amal to count yet';

  @override
  String get recentChanges => 'Recent changes';

  @override
  String get noGroups =>
      'No groups yet. Open the first one to start inviting people.';

  @override
  String get newGroup => 'New group';

  @override
  String get subGroup => 'New sub-group';

  @override
  String get groupName => 'Group name';

  @override
  String get create => 'Create';

  @override
  String get nameNeeded => 'Type a name.';

  @override
  String membersCount(int count) {
    final intl.NumberFormat countNumberFormat =
        intl.NumberFormat.decimalPattern(localeName);
    final String countString = countNumberFormat.format(count);

    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$countString members',
      one: '1 member',
      zero: 'No members',
    );
    return '$_temp0';
  }

  @override
  String get paused => 'Paused';

  @override
  String get pause => 'Pause';

  @override
  String get resume => 'Resume';

  @override
  String get invite => 'Invite code';

  @override
  String get inviteUses => 'How many people';

  @override
  String get inviteDays => 'Valid for days';

  @override
  String get inviteMake => 'Make code';

  @override
  String inviteReady(int uses, String day) {
    final intl.NumberFormat usesNumberFormat = intl.NumberFormat.decimalPattern(
      localeName,
    );
    final String usesString = usesNumberFormat.format(uses);

    return 'Up to $usesString people, until $day';
  }

  @override
  String get copy => 'Copy';

  @override
  String get copied => 'Copied';

  @override
  String get disband => 'Delete group';

  @override
  String disbandTitle(String name) {
    return 'Delete \"$name\"?';
  }

  @override
  String get disbandBody =>
      'The group, its sub-groups, their amal lists and invites are deleted. Members keep their own amal on their phones. This can\'t be undone.';

  @override
  String get disbandType => 'Type the group\'s name to confirm';

  @override
  String get selectGroup => 'Choose a group on the left.';

  @override
  String get periodDay => 'Today';

  @override
  String get periodWeek => '7 days';

  @override
  String get periodMonth => '30 days';

  @override
  String get wholeGroup => 'Whole group';

  @override
  String get subGroups => 'Sub-groups';

  @override
  String get members => 'Members';

  @override
  String get orderHint => 'Lowest first, so they can be encouraged.';

  @override
  String get noMembers => 'No members in this group yet.';

  @override
  String daysActive(int count) {
    final intl.NumberFormat countNumberFormat =
        intl.NumberFormat.decimalPattern(localeName);
    final String countString = countNumberFormat.format(count);

    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'active $countString days',
      one: 'active 1 day',
    );
    return '$_temp0';
  }

  @override
  String get scoresOnly =>
      'Scores only. Opening one person\'s day is done on the phone and is shown to them.';

  @override
  String get peopleBody =>
      'Owners run everything. Deputies help with what the Owners allow in Ecosystem.';

  @override
  String get you => 'You';

  @override
  String get noName => 'No group name';

  @override
  String givenOn(String day) {
    return 'Since $day';
  }

  @override
  String get giveRole => 'Give a role';

  @override
  String get accountId => 'Account code';

  @override
  String get accountIdHint =>
      'Copy a person\'s code from their row in Reports.';

  @override
  String get give => 'Give';

  @override
  String get removeRole => 'Remove';

  @override
  String removeRoleTitle(String name, String role) {
    return 'Remove $name as $role?';
  }

  @override
  String get ownersOnly => 'Only Owners give or remove roles.';

  @override
  String get joining => 'How new people join';

  @override
  String get signupInvite => 'Invite only';

  @override
  String get signupPublic => 'Open to all';

  @override
  String get signupInviteHint =>
      'Nobody can open an account without an invite code.';

  @override
  String get signupPublicHint =>
      'Anyone can open an account, but reaches no group without an invite.';

  @override
  String get creators => 'Who opens new main groups';

  @override
  String get creatorsOwners => 'Owners only';

  @override
  String get creatorsStaff => 'Owners and Deputies';

  @override
  String get deputies => 'What Deputies may do';

  @override
  String get deputyEveryday => 'Settings and notices';

  @override
  String get deputyGroups => 'Open, move and pause groups';

  @override
  String get deputyAdmins => 'Make admins';

  @override
  String get keepReports => 'Keep day reports';

  @override
  String get keepForever => 'Always';

  @override
  String keepDays(int count) {
    final intl.NumberFormat countNumberFormat =
        intl.NumberFormat.decimalPattern(localeName);
    final String countString = countNumberFormat.format(count);

    return '$countString days';
  }

  @override
  String get keepHint => 'Older ticks and view logs are deleted every hour.';

  @override
  String get notices => 'Notices';

  @override
  String get newNotice => 'New notice';

  @override
  String get noticeTitle => 'Title';

  @override
  String get noticeBody => 'Details (optional)';

  @override
  String get noticeHint => 'Shows in everyone\'s Jamaat tab for 7 days.';

  @override
  String get post => 'Post';

  @override
  String get noNotices => 'No notices right now.';

  @override
  String noticeUntil(String day) {
    return 'Until $day';
  }

  @override
  String get auditBody =>
      'Every role change and settings change, newest first. Accounts show by code: names live only inside groups.';

  @override
  String get noLog => 'No changes yet.';

  @override
  String get actionBootstrap => 'became the first Owner';

  @override
  String actionGrant(String role, String target) {
    return 'gave $role to $target';
  }

  @override
  String actionRevoke(String role, String target) {
    return 'removed $role from $target';
  }

  @override
  String actionSettings(String detail) {
    return 'changed settings: $detail';
  }

  @override
  String get system => 'The server';

  @override
  String get deleted => 'Deleted account';

  @override
  String get language => 'বাংলা';

  @override
  String get refresh => 'Refresh';

  @override
  String get noKeychainTitle => 'No keychain found';

  @override
  String get noKeychainBody =>
      'Amal Muhasabah keeps your 12 words in the system keychain, and none is running. On Linux, install and start GNOME Keyring or KWallet, then open the app again.';
}
