// ignore: unused_import
import 'package:intl/intl.dart' as intl;

import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for Bengali Bangla (`bn`).
class AppLocalizationsBn extends AppLocalizations {
  AppLocalizationsBn([String locale = 'bn']) : super(locale);

  @override
  String get appName => 'আমল মুহাসাবাহ';

  @override
  String get panelName => 'কন্ট্রোল প্যানেল';

  @override
  String get signInTitle => 'এই কম্পিউটারে আপনার অ্যাকাউন্ট আনুন';

  @override
  String get signInBody =>
      'যোগ দেওয়ার সময় লিখে রাখা ১২টি শব্দ লিখুন, ফাঁকা জায়গা দিয়ে। শব্দগুলো এই কম্পিউটারের কি-চেইনে থাকে, কোথাও পাঠানো হয় না।';

  @override
  String get serverAddress => 'সার্ভারের ঠিকানা';

  @override
  String get serverHint => 'https://jamaat.example.org';

  @override
  String get words => '১২টি শব্দ';

  @override
  String get signIn => 'প্রবেশ করুন';

  @override
  String get linkLater =>
      'ফোন দিয়ে QR কোড স্ক্যান করে যুক্ত করার সুবিধা পরের সংস্করণে আসবে।';

  @override
  String get errCount => 'ঠিক ১২টি শব্দ লিখুন।';

  @override
  String errWord(String word) {
    return '\"$word\" শব্দটি তালিকায় নেই। বানান দেখে নিন।';
  }

  @override
  String get errChecksum => 'শব্দগুলো মিলছে না। প্রতিটি শব্দ আবার দেখে নিন।';

  @override
  String get errAddress => 'সার্ভারের https ঠিকানা দিন।';

  @override
  String get errNoAccount => 'এই সার্ভারে এই শব্দের কোনো অ্যাকাউন্ট নেই।';

  @override
  String get errOffline => 'ইন্টারনেট সংযোগ নেই। সংযোগ পেলে আবার চেষ্টা করুন।';

  @override
  String get errForbidden => 'এর অনুমতি আপনার নেই।';

  @override
  String get errLastOwner => 'প্ল্যাটফর্মে অন্তত একজন মালিক থাকতেই হবে।';

  @override
  String get errNotFound => 'পাওয়া যায়নি। হয়তো সরিয়ে ফেলা হয়েছে।';

  @override
  String get errInvalid => 'কোনো ঘর খালি বা খুব লম্বা।';

  @override
  String get errRateLimited => 'একটু পরে আবার চেষ্টা করুন।';

  @override
  String get errOther => 'কিছু একটা ঠিকমতো হয়নি। একটু পরে আবার চেষ্টা করুন।';

  @override
  String get retry => 'আবার চেষ্টা করুন';

  @override
  String get cancel => 'বাতিল';

  @override
  String get save => 'সংরক্ষণ করুন';

  @override
  String get saved => 'সংরক্ষিত হয়েছে';

  @override
  String get navOverview => 'সারসংক্ষেপ';

  @override
  String get navTree => 'জামাতের গাছ';

  @override
  String get navReports => 'রিপোর্ট';

  @override
  String get navPeople => 'মানুষ ও দায়িত্ব';

  @override
  String get navEcosystem => 'ইকোসিস্টেম';

  @override
  String get navAudit => 'নিরাপত্তা ও হিসাব';

  @override
  String get signOut => 'এই কম্পিউটার থেকে বের হোন';

  @override
  String get signOutBody =>
      'এই কম্পিউটার থেকে শব্দগুলো মুছে যাবে। অ্যাকাউন্ট ও জামাত থেকে যাবে; ১২টি শব্দ দিয়ে আবার প্রবেশ করা যাবে।';

  @override
  String get roleOwner => 'মালিক';

  @override
  String get roleDeputy => 'সহকারী';

  @override
  String get roleMember => 'সদস্য';

  @override
  String get notStaffTitle => 'কন্ট্রোল প্যানেল মালিক ও সহকারীদের জন্য';

  @override
  String get notStaffBody =>
      'এই সার্ভারে আপনার অ্যাকাউন্টের এর কোনোটিই নেই। নিজের জামাতের জন্য ফোনের অ্যাপ ব্যবহার করুন।';

  @override
  String get statGroups => 'জামাত';

  @override
  String get statMembers => 'সদস্যপদ';

  @override
  String get statPaused => 'বন্ধ';

  @override
  String get statStaff => 'মালিক ও সহকারী';

  @override
  String get overviewWeek => 'গত ৭ দিন, পুরো প্ল্যাটফর্ম';

  @override
  String get overviewTopGroups => 'এই সপ্তাহে মূল জামাতগুলো';

  @override
  String get noActivity => 'এখনো গোনার মতো আমল নেই';

  @override
  String get recentChanges => 'সাম্প্রতিক পরিবর্তন';

  @override
  String get noGroups =>
      'এখনো কোনো জামাত নেই। প্রথমটি খুলে মানুষকে আমন্ত্রণ শুরু করুন।';

  @override
  String get newGroup => 'নতুন জামাত';

  @override
  String get subGroup => 'ভেতরে ছোট দল';

  @override
  String get groupName => 'জামাতের নাম';

  @override
  String get create => 'খুলুন';

  @override
  String get nameNeeded => 'একটি নাম লিখুন।';

  @override
  String membersCount(int count) {
    final intl.NumberFormat countNumberFormat =
        intl.NumberFormat.decimalPattern(localeName);
    final String countString = countNumberFormat.format(count);

    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$countString জন',
      zero: 'কোনো সদস্য নেই',
    );
    return '$_temp0';
  }

  @override
  String get paused => 'বন্ধ';

  @override
  String get pause => 'বন্ধ রাখুন';

  @override
  String get resume => 'চালু করুন';

  @override
  String get invite => 'আমন্ত্রণ কোড';

  @override
  String get inviteUses => 'কতজন যোগ দিতে পারবেন';

  @override
  String get inviteDays => 'কত দিন চলবে';

  @override
  String get inviteMake => 'কোড তৈরি করুন';

  @override
  String inviteReady(int uses, String day) {
    final intl.NumberFormat usesNumberFormat = intl.NumberFormat.decimalPattern(
      localeName,
    );
    final String usesString = usesNumberFormat.format(uses);

    return '$usesString জন পর্যন্ত, $day পর্যন্ত চলবে';
  }

  @override
  String get copy => 'কপি করুন';

  @override
  String get copied => 'কপি হয়েছে';

  @override
  String get disband => 'জামাত মুছে ফেলুন';

  @override
  String disbandTitle(String name) {
    return '\"$name\" মুছে ফেলবেন?';
  }

  @override
  String get disbandBody =>
      'জামাত, এর ভেতরের দল, আমলের তালিকা ও আমন্ত্রণ মুছে যাবে। সদস্যদের নিজের আমল তাদের ফোনে থাকবে। এটি আর ফেরানো যাবে না।';

  @override
  String get disbandType => 'নিশ্চিত করতে জামাতের নাম লিখুন';

  @override
  String get selectGroup => 'বাঁ দিক থেকে একটি জামাত বেছে নিন।';

  @override
  String get periodDay => 'আজ';

  @override
  String get periodWeek => '৭ দিন';

  @override
  String get periodMonth => '৩০ দিন';

  @override
  String get wholeGroup => 'পুরো জামাত';

  @override
  String get subGroups => 'ছোট দলগুলো';

  @override
  String get members => 'সদস্যরা';

  @override
  String get orderHint => 'কম যিনি পেরেছেন তিনি আগে, যেন উৎসাহ দেওয়া যায়।';

  @override
  String get noMembers => 'এই জামাতে এখনো কোনো সদস্য নেই।';

  @override
  String daysActive(int count) {
    final intl.NumberFormat countNumberFormat =
        intl.NumberFormat.decimalPattern(localeName);
    final String countString = countNumberFormat.format(count);

    return '$countString দিন সক্রিয়';
  }

  @override
  String get scoresOnly =>
      'শুধু হিসাবের সংখ্যা। কারো একদিনের হিসাব ফোন থেকে খোলা হয়, এবং তা তিনি দেখতে পান।';

  @override
  String get peopleBody =>
      'মালিকরা সবকিছু চালান। সহকারীরা ইকোসিস্টেমে মালিকদের অনুমতি দেওয়া কাজে সাহায্য করেন।';

  @override
  String get you => 'আপনি';

  @override
  String get noName => 'জামাতে নাম নেই';

  @override
  String givenOn(String day) {
    return '$day থেকে';
  }

  @override
  String get giveRole => 'দায়িত্ব দিন';

  @override
  String get accountId => 'অ্যাকাউন্ট কোড';

  @override
  String get accountIdHint =>
      'রিপোর্ট পাতায় মানুষটির সারি থেকে কোডটি কপি করুন।';

  @override
  String get give => 'দিন';

  @override
  String get removeRole => 'সরিয়ে দিন';

  @override
  String removeRoleTitle(String name, String role) {
    return '$name-কে $role পদ থেকে সরাবেন?';
  }

  @override
  String get ownersOnly => 'শুধু মালিকরা দায়িত্ব দেন বা সরান।';

  @override
  String get joining => 'নতুনরা কীভাবে যোগ দেবেন';

  @override
  String get signupInvite => 'শুধু আমন্ত্রণে';

  @override
  String get signupPublic => 'সবার জন্য খোলা';

  @override
  String get signupInviteHint =>
      'আমন্ত্রণ কোড ছাড়া কেউ অ্যাকাউন্ট খুলতে পারবেন না।';

  @override
  String get signupPublicHint =>
      'যে কেউ অ্যাকাউন্ট খুলতে পারবেন, তবে আমন্ত্রণ ছাড়া কোনো জামাতে ঢুকতে পারবেন না।';

  @override
  String get creators => 'নতুন মূল জামাত কারা খুলবেন';

  @override
  String get creatorsOwners => 'শুধু মালিকরা';

  @override
  String get creatorsStaff => 'মালিক ও সহকারীরা';

  @override
  String get deputies => 'সহকারীরা যা পারবেন';

  @override
  String get deputyEveryday => 'সেটিংস ও ঘোষণা';

  @override
  String get deputyGroups => 'জামাত খোলা, সরানো ও বন্ধ করা';

  @override
  String get deputyAdmins => 'অ্যাডমিন বানানো';

  @override
  String get keepReports => 'দিনের হিসাব কতদিন রাখা হবে';

  @override
  String get keepForever => 'সবসময়';

  @override
  String keepDays(int count) {
    final intl.NumberFormat countNumberFormat =
        intl.NumberFormat.decimalPattern(localeName);
    final String countString = countNumberFormat.format(count);

    return '$countString দিন';
  }

  @override
  String get keepHint =>
      'এর চেয়ে পুরোনো হিসাব ও দেখার তালিকা প্রতি ঘণ্টায় মুছে যায়।';

  @override
  String get notices => 'ঘোষণা';

  @override
  String get newNotice => 'নতুন ঘোষণা';

  @override
  String get noticeTitle => 'শিরোনাম';

  @override
  String get noticeBody => 'বিস্তারিত (ঐচ্ছিক)';

  @override
  String get noticeHint => 'ঘোষণাটি সবার জামাত ট্যাবে ৭ দিন থাকবে।';

  @override
  String get post => 'ঘোষণা দিন';

  @override
  String get noNotices => 'এখন কোনো ঘোষণা নেই।';

  @override
  String noticeUntil(String day) {
    return '$day পর্যন্ত';
  }

  @override
  String get auditBody =>
      'প্রতিটি দায়িত্ব ও সেটিংসের পরিবর্তন, নতুনগুলো আগে। অ্যাকাউন্ট কোড দিয়ে দেখানো হয়: নাম শুধু জামাতের ভেতরেই থাকে।';

  @override
  String get noLog => 'এখনো কোনো পরিবর্তন নেই।';

  @override
  String get actionBootstrap => 'প্রথম মালিক হয়েছেন';

  @override
  String actionGrant(String role, String target) {
    return '$target-কে $role পদ দিয়েছেন';
  }

  @override
  String actionRevoke(String role, String target) {
    return '$target-কে $role পদ থেকে সরিয়েছেন';
  }

  @override
  String actionSettings(String detail) {
    return 'সেটিংস বদলেছেন: $detail';
  }

  @override
  String get system => 'সার্ভার';

  @override
  String get deleted => 'মুছে যাওয়া অ্যাকাউন্ট';

  @override
  String get language => 'English';

  @override
  String get refresh => 'আবার আনুন';

  @override
  String get noKeychainTitle => 'কোনো কি-চেইন পাওয়া যায়নি';

  @override
  String get noKeychainBody =>
      'আমল মুহাসাবাহ আপনার ১২টি শব্দ সিস্টেমের কি-চেইনে রাখে, কিন্তু কোনোটি চালু নেই। লিনাক্সে GNOME Keyring বা KWallet ইনস্টল করে চালু করুন, তারপর অ্যাপটি আবার খুলুন।';
}
