import 'dart:async';

import 'package:flutter/foundation.dart';
import 'package:flutter/widgets.dart';
import 'package:material_ui/material_ui.dart' show GlobalMaterialLocalizations;
import 'package:intl/intl.dart' as intl;

import 'app_localizations_bn.dart';
import 'app_localizations_en.dart';

// ignore_for_file: type=lint

/// Callers can lookup localized strings with an instance of AppLocalizations
/// returned by `AppLocalizations.of(context)`.
///
/// Applications need to include `AppLocalizations.delegate()` in their app's
/// `localizationDelegates` list, and the locales they support in the app's
/// `supportedLocales` list. For example:
///
/// ```dart
/// import 'l10n/app_localizations.dart';
///
/// return MaterialApp(
///   localizationsDelegates: AppLocalizations.localizationsDelegates,
///   supportedLocales: AppLocalizations.supportedLocales,
///   home: MyApplicationHome(),
/// );
/// ```
///
/// ## Update pubspec.yaml
///
/// Please make sure to update your pubspec.yaml to include the following
/// packages:
///
/// ```yaml
/// dependencies:
///   # Internationalization support.
///   flutter_localizations:
///     sdk: flutter
///   intl: any # Use the pinned version from flutter_localizations
///
///   # Rest of dependencies
/// ```
///
/// ## iOS Applications
///
/// iOS applications define key application metadata, including supported
/// locales, in an Info.plist file that is built into the application bundle.
/// To configure the locales supported by your app, you’ll need to edit this
/// file.
///
/// First, open your project’s ios/Runner.xcworkspace Xcode workspace file.
/// Then, in the Project Navigator, open the Info.plist file under the Runner
/// project’s Runner folder.
///
/// Next, select the Information Property List item, select Add Item from the
/// Editor menu, then select Localizations from the pop-up menu.
///
/// Select and expand the newly-created Localizations item then, for each
/// locale your application supports, add a new item and select the locale
/// you wish to add from the pop-up menu in the Value field. This list should
/// be consistent with the languages listed in the AppLocalizations.supportedLocales
/// property.
abstract class AppLocalizations {
  AppLocalizations(String locale)
    : localeName = intl.Intl.canonicalizedLocale(locale.toString());

  final String localeName;

  static AppLocalizations of(BuildContext context) {
    return Localizations.of<AppLocalizations>(context, AppLocalizations)!;
  }

  static const LocalizationsDelegate<AppLocalizations> delegate =
      _AppLocalizationsDelegate();

  /// A list of this localizations delegate along with the default localizations
  /// delegates.
  ///
  /// Returns a list of localizations delegates containing this delegate along with
  /// GlobalMaterialLocalizations.delegates.
  ///
  /// Additional delegates can be added by appending to this list in
  /// MaterialApp. This list does not have to be used at all if a custom list
  /// of delegates is preferred or required.
  static const List<LocalizationsDelegate<dynamic>> localizationsDelegates =
      <LocalizationsDelegate<dynamic>>[
        delegate,
        ...GlobalMaterialLocalizations.delegates,
      ];

  /// A list of this localizations delegate's supported locales.
  static const List<Locale> supportedLocales = <Locale>[
    Locale('bn'),
    Locale('en'),
  ];

  /// No description provided for @appName.
  ///
  /// In en, this message translates to:
  /// **'Amal Muhasabah'**
  String get appName;

  /// No description provided for @panelName.
  ///
  /// In en, this message translates to:
  /// **'Control panel'**
  String get panelName;

  /// No description provided for @signInTitle.
  ///
  /// In en, this message translates to:
  /// **'Bring your account to this computer'**
  String get signInTitle;

  /// No description provided for @signInBody.
  ///
  /// In en, this message translates to:
  /// **'Type the 12 words you wrote down when you joined, with spaces between them. They stay in this computer\'s keychain and are never sent.'**
  String get signInBody;

  /// No description provided for @serverAddress.
  ///
  /// In en, this message translates to:
  /// **'Server address'**
  String get serverAddress;

  /// No description provided for @serverHint.
  ///
  /// In en, this message translates to:
  /// **'https://jamaat.example.org'**
  String get serverHint;

  /// No description provided for @words.
  ///
  /// In en, this message translates to:
  /// **'12 words'**
  String get words;

  /// No description provided for @signIn.
  ///
  /// In en, this message translates to:
  /// **'Sign in'**
  String get signIn;

  /// No description provided for @linkLater.
  ///
  /// In en, this message translates to:
  /// **'Linking with your phone by a QR code comes in a later version.'**
  String get linkLater;

  /// No description provided for @errCount.
  ///
  /// In en, this message translates to:
  /// **'Type exactly 12 words.'**
  String get errCount;

  /// No description provided for @errWord.
  ///
  /// In en, this message translates to:
  /// **'\"{word}\" is not one of the words. Check its spelling.'**
  String errWord(String word);

  /// No description provided for @errChecksum.
  ///
  /// In en, this message translates to:
  /// **'The words don\'t match. Check each word again.'**
  String get errChecksum;

  /// No description provided for @errAddress.
  ///
  /// In en, this message translates to:
  /// **'Use the server\'s https address.'**
  String get errAddress;

  /// No description provided for @errNoAccount.
  ///
  /// In en, this message translates to:
  /// **'This server has no account for these words.'**
  String get errNoAccount;

  /// No description provided for @errOffline.
  ///
  /// In en, this message translates to:
  /// **'No internet connection. Try again when you\'re connected.'**
  String get errOffline;

  /// No description provided for @errForbidden.
  ///
  /// In en, this message translates to:
  /// **'You don\'t have permission for this.'**
  String get errForbidden;

  /// No description provided for @errLastOwner.
  ///
  /// In en, this message translates to:
  /// **'The platform must keep at least one Owner.'**
  String get errLastOwner;

  /// No description provided for @errNotFound.
  ///
  /// In en, this message translates to:
  /// **'Not found. It may have been removed.'**
  String get errNotFound;

  /// No description provided for @errInvalid.
  ///
  /// In en, this message translates to:
  /// **'A value is missing or too long.'**
  String get errInvalid;

  /// No description provided for @errRateLimited.
  ///
  /// In en, this message translates to:
  /// **'Too many tries. Try again in a minute.'**
  String get errRateLimited;

  /// No description provided for @errOther.
  ///
  /// In en, this message translates to:
  /// **'Something went wrong. Try again in a moment.'**
  String get errOther;

  /// No description provided for @retry.
  ///
  /// In en, this message translates to:
  /// **'Try again'**
  String get retry;

  /// No description provided for @cancel.
  ///
  /// In en, this message translates to:
  /// **'Cancel'**
  String get cancel;

  /// No description provided for @save.
  ///
  /// In en, this message translates to:
  /// **'Save'**
  String get save;

  /// No description provided for @saved.
  ///
  /// In en, this message translates to:
  /// **'Saved'**
  String get saved;

  /// No description provided for @navOverview.
  ///
  /// In en, this message translates to:
  /// **'Overview'**
  String get navOverview;

  /// No description provided for @navTree.
  ///
  /// In en, this message translates to:
  /// **'Group tree'**
  String get navTree;

  /// No description provided for @navReports.
  ///
  /// In en, this message translates to:
  /// **'Reports'**
  String get navReports;

  /// No description provided for @navPeople.
  ///
  /// In en, this message translates to:
  /// **'People and roles'**
  String get navPeople;

  /// No description provided for @navEcosystem.
  ///
  /// In en, this message translates to:
  /// **'Platform settings'**
  String get navEcosystem;

  /// No description provided for @navAudit.
  ///
  /// In en, this message translates to:
  /// **'Safety and audit'**
  String get navAudit;

  /// No description provided for @signOut.
  ///
  /// In en, this message translates to:
  /// **'Sign out of this computer'**
  String get signOut;

  /// No description provided for @signOutBody.
  ///
  /// In en, this message translates to:
  /// **'Your words are removed from this computer. Your account and groups stay; sign in again with the 12 words.'**
  String get signOutBody;

  /// No description provided for @roleOwner.
  ///
  /// In en, this message translates to:
  /// **'Owner'**
  String get roleOwner;

  /// No description provided for @roleDeputy.
  ///
  /// In en, this message translates to:
  /// **'Deputy'**
  String get roleDeputy;

  /// No description provided for @roleMember.
  ///
  /// In en, this message translates to:
  /// **'Member'**
  String get roleMember;

  /// No description provided for @notStaffTitle.
  ///
  /// In en, this message translates to:
  /// **'The control panel is for Owners and Deputies'**
  String get notStaffTitle;

  /// No description provided for @notStaffBody.
  ///
  /// In en, this message translates to:
  /// **'Your account holds neither role on this server. Use the phone app for your groups.'**
  String get notStaffBody;

  /// No description provided for @statGroups.
  ///
  /// In en, this message translates to:
  /// **'Groups'**
  String get statGroups;

  /// No description provided for @statMembers.
  ///
  /// In en, this message translates to:
  /// **'Memberships'**
  String get statMembers;

  /// No description provided for @statPaused.
  ///
  /// In en, this message translates to:
  /// **'Paused'**
  String get statPaused;

  /// No description provided for @statStaff.
  ///
  /// In en, this message translates to:
  /// **'Owners and Deputies'**
  String get statStaff;

  /// No description provided for @overviewWeek.
  ///
  /// In en, this message translates to:
  /// **'Last 7 days, whole platform'**
  String get overviewWeek;

  /// No description provided for @overviewTopGroups.
  ///
  /// In en, this message translates to:
  /// **'Main groups this week'**
  String get overviewTopGroups;

  /// No description provided for @noActivity.
  ///
  /// In en, this message translates to:
  /// **'No amal to count yet'**
  String get noActivity;

  /// No description provided for @recentChanges.
  ///
  /// In en, this message translates to:
  /// **'Recent changes'**
  String get recentChanges;

  /// No description provided for @noGroups.
  ///
  /// In en, this message translates to:
  /// **'No groups yet. Open the first one to start inviting people.'**
  String get noGroups;

  /// No description provided for @newGroup.
  ///
  /// In en, this message translates to:
  /// **'New group'**
  String get newGroup;

  /// No description provided for @subGroup.
  ///
  /// In en, this message translates to:
  /// **'New sub-group'**
  String get subGroup;

  /// No description provided for @groupName.
  ///
  /// In en, this message translates to:
  /// **'Group name'**
  String get groupName;

  /// No description provided for @create.
  ///
  /// In en, this message translates to:
  /// **'Create'**
  String get create;

  /// No description provided for @nameNeeded.
  ///
  /// In en, this message translates to:
  /// **'Type a name.'**
  String get nameNeeded;

  /// No description provided for @membersCount.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =0{No members} =1{1 member} other{{count} members}}'**
  String membersCount(int count);

  /// No description provided for @paused.
  ///
  /// In en, this message translates to:
  /// **'Paused'**
  String get paused;

  /// No description provided for @pause.
  ///
  /// In en, this message translates to:
  /// **'Pause'**
  String get pause;

  /// No description provided for @resume.
  ///
  /// In en, this message translates to:
  /// **'Resume'**
  String get resume;

  /// No description provided for @invite.
  ///
  /// In en, this message translates to:
  /// **'Invite code'**
  String get invite;

  /// No description provided for @inviteUses.
  ///
  /// In en, this message translates to:
  /// **'How many people'**
  String get inviteUses;

  /// No description provided for @inviteDays.
  ///
  /// In en, this message translates to:
  /// **'Valid for days'**
  String get inviteDays;

  /// No description provided for @inviteMake.
  ///
  /// In en, this message translates to:
  /// **'Make code'**
  String get inviteMake;

  /// No description provided for @inviteReady.
  ///
  /// In en, this message translates to:
  /// **'Up to {uses} people, until {day}'**
  String inviteReady(int uses, String day);

  /// No description provided for @copy.
  ///
  /// In en, this message translates to:
  /// **'Copy'**
  String get copy;

  /// No description provided for @copied.
  ///
  /// In en, this message translates to:
  /// **'Copied'**
  String get copied;

  /// No description provided for @disband.
  ///
  /// In en, this message translates to:
  /// **'Delete group'**
  String get disband;

  /// No description provided for @disbandTitle.
  ///
  /// In en, this message translates to:
  /// **'Delete \"{name}\"?'**
  String disbandTitle(String name);

  /// No description provided for @disbandBody.
  ///
  /// In en, this message translates to:
  /// **'The group, its sub-groups, their amal lists and invites are deleted. Members keep their own amal on their phones. This can\'t be undone.'**
  String get disbandBody;

  /// No description provided for @disbandType.
  ///
  /// In en, this message translates to:
  /// **'Type the group\'s name to confirm'**
  String get disbandType;

  /// No description provided for @selectGroup.
  ///
  /// In en, this message translates to:
  /// **'Choose a group on the left.'**
  String get selectGroup;

  /// No description provided for @periodDay.
  ///
  /// In en, this message translates to:
  /// **'Today'**
  String get periodDay;

  /// No description provided for @periodWeek.
  ///
  /// In en, this message translates to:
  /// **'7 days'**
  String get periodWeek;

  /// No description provided for @periodMonth.
  ///
  /// In en, this message translates to:
  /// **'30 days'**
  String get periodMonth;

  /// No description provided for @wholeGroup.
  ///
  /// In en, this message translates to:
  /// **'Whole group'**
  String get wholeGroup;

  /// No description provided for @subGroups.
  ///
  /// In en, this message translates to:
  /// **'Sub-groups'**
  String get subGroups;

  /// No description provided for @members.
  ///
  /// In en, this message translates to:
  /// **'Members'**
  String get members;

  /// No description provided for @orderHint.
  ///
  /// In en, this message translates to:
  /// **'Lowest first, so they can be encouraged.'**
  String get orderHint;

  /// No description provided for @noMembers.
  ///
  /// In en, this message translates to:
  /// **'No members in this group yet.'**
  String get noMembers;

  /// No description provided for @daysActive.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{active 1 day} other{active {count} days}}'**
  String daysActive(int count);

  /// No description provided for @scoresOnly.
  ///
  /// In en, this message translates to:
  /// **'Scores only. Opening one person\'s day is done on the phone and is shown to them.'**
  String get scoresOnly;

  /// No description provided for @peopleBody.
  ///
  /// In en, this message translates to:
  /// **'Owners run everything. Deputies help with what the Owners allow in Ecosystem.'**
  String get peopleBody;

  /// No description provided for @you.
  ///
  /// In en, this message translates to:
  /// **'You'**
  String get you;

  /// No description provided for @noName.
  ///
  /// In en, this message translates to:
  /// **'No group name'**
  String get noName;

  /// No description provided for @givenOn.
  ///
  /// In en, this message translates to:
  /// **'Since {day}'**
  String givenOn(String day);

  /// No description provided for @giveRole.
  ///
  /// In en, this message translates to:
  /// **'Give a role'**
  String get giveRole;

  /// No description provided for @accountId.
  ///
  /// In en, this message translates to:
  /// **'Account code'**
  String get accountId;

  /// No description provided for @accountIdHint.
  ///
  /// In en, this message translates to:
  /// **'Copy a person\'s code from their row in Reports.'**
  String get accountIdHint;

  /// No description provided for @give.
  ///
  /// In en, this message translates to:
  /// **'Give'**
  String get give;

  /// No description provided for @removeRole.
  ///
  /// In en, this message translates to:
  /// **'Remove'**
  String get removeRole;

  /// No description provided for @removeRoleTitle.
  ///
  /// In en, this message translates to:
  /// **'Remove {name} as {role}?'**
  String removeRoleTitle(String name, String role);

  /// No description provided for @ownersOnly.
  ///
  /// In en, this message translates to:
  /// **'Only Owners give or remove roles.'**
  String get ownersOnly;

  /// No description provided for @joining.
  ///
  /// In en, this message translates to:
  /// **'How new people join'**
  String get joining;

  /// No description provided for @signupInvite.
  ///
  /// In en, this message translates to:
  /// **'Invite only'**
  String get signupInvite;

  /// No description provided for @signupPublic.
  ///
  /// In en, this message translates to:
  /// **'Open to all'**
  String get signupPublic;

  /// No description provided for @signupInviteHint.
  ///
  /// In en, this message translates to:
  /// **'Nobody can open an account without an invite code.'**
  String get signupInviteHint;

  /// No description provided for @signupPublicHint.
  ///
  /// In en, this message translates to:
  /// **'Anyone can open an account, but reaches no group without an invite.'**
  String get signupPublicHint;

  /// No description provided for @creators.
  ///
  /// In en, this message translates to:
  /// **'Who opens new main groups'**
  String get creators;

  /// No description provided for @creatorsOwners.
  ///
  /// In en, this message translates to:
  /// **'Owners only'**
  String get creatorsOwners;

  /// No description provided for @creatorsStaff.
  ///
  /// In en, this message translates to:
  /// **'Owners and Deputies'**
  String get creatorsStaff;

  /// No description provided for @deputies.
  ///
  /// In en, this message translates to:
  /// **'What Deputies may do'**
  String get deputies;

  /// No description provided for @deputyEveryday.
  ///
  /// In en, this message translates to:
  /// **'Settings and notices'**
  String get deputyEveryday;

  /// No description provided for @deputyGroups.
  ///
  /// In en, this message translates to:
  /// **'Open, move and pause groups'**
  String get deputyGroups;

  /// No description provided for @deputyAdmins.
  ///
  /// In en, this message translates to:
  /// **'Make admins'**
  String get deputyAdmins;

  /// No description provided for @keepReports.
  ///
  /// In en, this message translates to:
  /// **'Keep day reports'**
  String get keepReports;

  /// No description provided for @keepForever.
  ///
  /// In en, this message translates to:
  /// **'Always'**
  String get keepForever;

  /// No description provided for @keepDays.
  ///
  /// In en, this message translates to:
  /// **'{count} days'**
  String keepDays(int count);

  /// No description provided for @keepHint.
  ///
  /// In en, this message translates to:
  /// **'Older ticks and view logs are deleted every hour.'**
  String get keepHint;

  /// No description provided for @notices.
  ///
  /// In en, this message translates to:
  /// **'Notices'**
  String get notices;

  /// No description provided for @newNotice.
  ///
  /// In en, this message translates to:
  /// **'New notice'**
  String get newNotice;

  /// No description provided for @noticeTitle.
  ///
  /// In en, this message translates to:
  /// **'Title'**
  String get noticeTitle;

  /// No description provided for @noticeBody.
  ///
  /// In en, this message translates to:
  /// **'Details (optional)'**
  String get noticeBody;

  /// No description provided for @noticeHint.
  ///
  /// In en, this message translates to:
  /// **'Shows in everyone\'s Jamaat tab for 7 days.'**
  String get noticeHint;

  /// No description provided for @post.
  ///
  /// In en, this message translates to:
  /// **'Post'**
  String get post;

  /// No description provided for @noNotices.
  ///
  /// In en, this message translates to:
  /// **'No notices right now.'**
  String get noNotices;

  /// No description provided for @noticeUntil.
  ///
  /// In en, this message translates to:
  /// **'Until {day}'**
  String noticeUntil(String day);

  /// No description provided for @auditBody.
  ///
  /// In en, this message translates to:
  /// **'Every role change and settings change, newest first. Accounts show by code: names live only inside groups.'**
  String get auditBody;

  /// No description provided for @noLog.
  ///
  /// In en, this message translates to:
  /// **'No changes yet.'**
  String get noLog;

  /// No description provided for @actionBootstrap.
  ///
  /// In en, this message translates to:
  /// **'became the first Owner'**
  String get actionBootstrap;

  /// No description provided for @actionGrant.
  ///
  /// In en, this message translates to:
  /// **'gave {role} to {target}'**
  String actionGrant(String role, String target);

  /// No description provided for @actionRevoke.
  ///
  /// In en, this message translates to:
  /// **'removed {role} from {target}'**
  String actionRevoke(String role, String target);

  /// No description provided for @actionSettings.
  ///
  /// In en, this message translates to:
  /// **'changed settings: {detail}'**
  String actionSettings(String detail);

  /// No description provided for @system.
  ///
  /// In en, this message translates to:
  /// **'The server'**
  String get system;

  /// No description provided for @deleted.
  ///
  /// In en, this message translates to:
  /// **'Deleted account'**
  String get deleted;

  /// No description provided for @language.
  ///
  /// In en, this message translates to:
  /// **'বাংলা'**
  String get language;

  /// No description provided for @refresh.
  ///
  /// In en, this message translates to:
  /// **'Refresh'**
  String get refresh;

  /// No description provided for @noKeychainTitle.
  ///
  /// In en, this message translates to:
  /// **'No keychain found'**
  String get noKeychainTitle;

  /// No description provided for @noKeychainBody.
  ///
  /// In en, this message translates to:
  /// **'Amal Muhasabah keeps your 12 words in the system keychain, and none is running. On Linux, install and start GNOME Keyring or KWallet, then open the app again.'**
  String get noKeychainBody;
}

class _AppLocalizationsDelegate
    extends LocalizationsDelegate<AppLocalizations> {
  const _AppLocalizationsDelegate();

  @override
  Future<AppLocalizations> load(Locale locale) {
    return SynchronousFuture<AppLocalizations>(lookupAppLocalizations(locale));
  }

  @override
  bool isSupported(Locale locale) =>
      <String>['bn', 'en'].contains(locale.languageCode);

  @override
  bool shouldReload(_AppLocalizationsDelegate old) => false;
}

AppLocalizations lookupAppLocalizations(Locale locale) {
  // Lookup logic when only language code is specified.
  switch (locale.languageCode) {
    case 'bn':
      return AppLocalizationsBn();
    case 'en':
      return AppLocalizationsEn();
  }

  throw FlutterError(
    'AppLocalizations.delegate failed to load unsupported locale "$locale". This is likely '
    'an issue with the localizations generation tool. Please file an issue '
    'on GitHub with a reproducible sample app and the gen-l10n configuration '
    'that was used.',
  );
}
