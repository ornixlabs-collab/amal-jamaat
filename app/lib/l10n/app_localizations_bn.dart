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
  String get panelName => 'নিয়ন্ত্রণ প্যানেল';

  @override
  String get signInTitle => 'এই কম্পিউটারে আপনার অ্যাকাউন্টে প্রবেশ করুন';

  @override
  String get signInBody =>
      'অ্যাকাউন্ট খোলার সময় সংরক্ষিত ১২টি শব্দ ফাঁকা স্থান দিয়ে লিখুন। শব্দগুলো এই কম্পিউটারের কি-চেইনে সুরক্ষিত থাকে এবং কোথাও পাঠানো হয় না।';

  @override
  String get serverAddress => 'সার্ভারের ঠিকানা';

  @override
  String get serverHint => 'https://jamaat.example.org';

  @override
  String get words => '১২টি পুনরুদ্ধার শব্দ';

  @override
  String get signIn => 'প্রবেশ করুন';

  @override
  String get linkLater =>
      'ফোনের মাধ্যমে QR কোড স্ক্যান করে সংযুক্ত করার সুবিধা পরবর্তী সংস্করণে যুক্ত হবে।';

  @override
  String get errCount => 'ঠিক ১২টি শব্দ লিখুন।';

  @override
  String errWord(String word) {
    return '\"$word\" শব্দটি তালিকায় নেই। অনুগ্রহ করে বানান যাচাই করুন।';
  }

  @override
  String get errChecksum =>
      'শব্দগুলো মিলছে না। অনুগ্রহ করে প্রতিটি শব্দ পুনরায় যাচাই করুন।';

  @override
  String get errAddress => 'সার্ভারের সঠিক https ঠিকানা লিখুন।';

  @override
  String get errNoAccount =>
      'এই সার্ভারে এই শব্দগুলোর কোনো অ্যাকাউন্ট পাওয়া যায়নি।';

  @override
  String get errOffline =>
      'ইন্টারনেট সংযোগ নেই। সংযোগ পুনঃস্থাপিত হলে আবার চেষ্টা করুন।';

  @override
  String get errForbidden => 'এই কাজের অনুমতি আপনার নেই।';

  @override
  String get errLastOwner => 'প্ল্যাটফর্মে অন্তত একজন পরিচালক থাকা আবশ্যক।';

  @override
  String get errNotFound => 'পাওয়া যায়নি। সম্ভবত এটি সরিয়ে ফেলা হয়েছে।';

  @override
  String get errInvalid =>
      'কোনো তথ্য অনুপস্থিত অথবা নির্ধারিত সীমার চেয়ে দীর্ঘ।';

  @override
  String get errRateLimited =>
      'অনেকবার চেষ্টা করা হয়েছে। এক মিনিট পর আবার চেষ্টা করুন।';

  @override
  String get errOther => 'একটি সমস্যা হয়েছে। কিছুক্ষণ পর আবার চেষ্টা করুন।';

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
  String get navTree => 'জামাত কাঠামো';

  @override
  String get navReports => 'প্রতিবেদন';

  @override
  String get navPeople => 'ভূমিকা ও অনুমতি';

  @override
  String get navEcosystem => 'প্ল্যাটফর্ম সেটিংস';

  @override
  String get navAudit => 'নিরাপত্তা ও নিরীক্ষা';

  @override
  String get signOut => 'এই কম্পিউটার থেকে সাইন আউট করুন';

  @override
  String get signOutBody =>
      'এই কম্পিউটার থেকে আপনার শব্দগুলো মুছে ফেলা হবে। অ্যাকাউন্ট ও জামাত অপরিবর্তিত থাকবে; ১২টি শব্দ দিয়ে পুনরায় প্রবেশ করা যাবে।';

  @override
  String get roleOwner => 'পরিচালক';

  @override
  String get roleDeputy => 'সহকারী পরিচালক';

  @override
  String get roleMember => 'সদস্য';

  @override
  String get notStaffTitle =>
      'নিয়ন্ত্রণ প্যানেল শুধু পরিচালক ও সহকারী পরিচালকদের জন্য';

  @override
  String get notStaffBody =>
      'এই সার্ভারে আপনার অ্যাকাউন্টের কোনো প্রশাসনিক ভূমিকা নেই। নিজের জামাতের জন্য ফোনের অ্যাপ ব্যবহার করুন।';

  @override
  String get statGroups => 'জামাত';

  @override
  String get statMembers => 'সদস্যপদ';

  @override
  String get statPaused => 'স্থগিত';

  @override
  String get statStaff => 'পরিচালক ও সহকারী';

  @override
  String get overviewWeek => 'গত ৭ দিন, সমগ্র প্ল্যাটফর্ম';

  @override
  String get overviewTopGroups => 'এ সপ্তাহে প্রধান জামাতসমূহ';

  @override
  String get noActivity => 'এখনো গণনাযোগ্য কোনো আমল নেই';

  @override
  String get recentChanges => 'সাম্প্রতিক পরিবর্তন';

  @override
  String get noGroups =>
      'এখনো কোনো জামাত নেই। প্রথম জামাত তৈরি করে সদস্যদের আমন্ত্রণ জানান।';

  @override
  String get newGroup => 'নতুন জামাত';

  @override
  String get subGroup => 'নতুন উপ-জামাত';

  @override
  String get groupName => 'জামাতের নাম';

  @override
  String get create => 'তৈরি করুন';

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
      other: '$countString জন সদস্য',
      zero: 'কোনো সদস্য নেই',
    );
    return '$_temp0';
  }

  @override
  String get paused => 'স্থগিত';

  @override
  String get pause => 'স্থগিত করুন';

  @override
  String get resume => 'পুনরায় চালু করুন';

  @override
  String get invite => 'আমন্ত্রণ কোড';

  @override
  String get inviteUses => 'সর্বোচ্চ সদস্য';

  @override
  String get inviteDays => 'মেয়াদ (দিন)';

  @override
  String get inviteMake => 'কোড তৈরি করুন';

  @override
  String inviteReady(int uses, String day) {
    final intl.NumberFormat usesNumberFormat = intl.NumberFormat.decimalPattern(
      localeName,
    );
    final String usesString = usesNumberFormat.format(uses);

    return 'সর্বোচ্চ $usesString জন, $day পর্যন্ত বৈধ';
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
      'জামাত, এর সব উপ-জামাত, আমলের তালিকা ও আমন্ত্রণ স্থায়ীভাবে মুছে যাবে। সদস্যদের ব্যক্তিগত আমল তাদের ফোনে সংরক্ষিত থাকবে। এই কাজ আর ফেরানো যাবে না।';

  @override
  String get disbandType => 'নিশ্চিত করতে জামাতের নাম হুবহু লিখুন';

  @override
  String get selectGroup => 'বাঁ দিকের তালিকা থেকে একটি জামাত নির্বাচন করুন।';

  @override
  String get periodDay => 'আজ';

  @override
  String get periodWeek => '৭ দিন';

  @override
  String get periodMonth => '৩০ দিন';

  @override
  String get wholeGroup => 'সমগ্র জামাত';

  @override
  String get subGroups => 'উপ-জামাতসমূহ';

  @override
  String get members => 'সদস্যবৃন্দ';

  @override
  String get orderHint =>
      'যাঁদের অগ্রগতি কম, তাঁরা আগে দেখানো হয়েছে, যেন উৎসাহ দেওয়া যায়।';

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
      'শুধু সংখ্যাভিত্তিক ফলাফল। কোনো সদস্যের দৈনিক বিবরণ ফোন থেকে দেখা যায় এবং তা সংশ্লিষ্ট সদস্যকে জানানো হয়।';

  @override
  String get peopleBody =>
      'পরিচালকগণ সমগ্র প্ল্যাটফর্ম পরিচালনা করেন। সহকারী পরিচালকগণ প্ল্যাটফর্ম সেটিংসে অনুমোদিত কাজগুলো করতে পারেন।';

  @override
  String get you => 'আপনি';

  @override
  String get noName => 'নাম নির্ধারিত নেই';

  @override
  String givenOn(String day) {
    return '$day থেকে';
  }

  @override
  String get giveRole => 'ভূমিকা প্রদান';

  @override
  String get accountId => 'অ্যাকাউন্ট কোড';

  @override
  String get accountIdHint =>
      'প্রতিবেদন পাতায় সংশ্লিষ্ট সদস্যের সারি থেকে কোডটি কপি করুন।';

  @override
  String get give => 'প্রদান করুন';

  @override
  String get removeRole => 'অপসারণ';

  @override
  String removeRoleTitle(String name, String role) {
    return '$name-কে $role পদ থেকে অপসারণ করবেন?';
  }

  @override
  String get ownersOnly => 'শুধু পরিচালকগণ ভূমিকা প্রদান বা অপসারণ করতে পারেন।';

  @override
  String get joining => 'নতুন সদস্যদের যোগদান';

  @override
  String get signupInvite => 'শুধু আমন্ত্রণের মাধ্যমে';

  @override
  String get signupPublic => 'সবার জন্য উন্মুক্ত';

  @override
  String get signupInviteHint =>
      'আমন্ত্রণ কোড ছাড়া কেউ অ্যাকাউন্ট খুলতে পারবেন না।';

  @override
  String get signupPublicHint =>
      'যে কেউ অ্যাকাউন্ট খুলতে পারবেন, তবে আমন্ত্রণ ছাড়া কোনো জামাতে যোগ দিতে পারবেন না।';

  @override
  String get creators => 'নতুন প্রধান জামাত তৈরির অনুমতি';

  @override
  String get creatorsOwners => 'শুধু পরিচালকগণ';

  @override
  String get creatorsStaff => 'পরিচালক ও সহকারী পরিচালকগণ';

  @override
  String get deputies => 'সহকারী পরিচালকদের অনুমতি';

  @override
  String get deputyEveryday => 'সেটিংস ও বিজ্ঞপ্তি';

  @override
  String get deputyGroups => 'জামাত তৈরি, স্থানান্তর ও স্থগিত করা';

  @override
  String get deputyAdmins => 'অ্যাডমিন নিয়োগ';

  @override
  String get keepReports => 'দৈনিক প্রতিবেদন সংরক্ষণের মেয়াদ';

  @override
  String get keepForever => 'স্থায়ীভাবে';

  @override
  String keepDays(int count) {
    final intl.NumberFormat countNumberFormat =
        intl.NumberFormat.decimalPattern(localeName);
    final String countString = countNumberFormat.format(count);

    return '$countString দিন';
  }

  @override
  String get keepHint =>
      'এর চেয়ে পুরোনো আমলের তথ্য ও দেখার রেকর্ড প্রতি ঘণ্টায় মুছে ফেলা হয়।';

  @override
  String get notices => 'বিজ্ঞপ্তি';

  @override
  String get newNotice => 'নতুন বিজ্ঞপ্তি';

  @override
  String get noticeTitle => 'শিরোনাম';

  @override
  String get noticeBody => 'বিস্তারিত (ঐচ্ছিক)';

  @override
  String get noticeHint =>
      'বিজ্ঞপ্তিটি সকল সদস্যের জামাত ট্যাবে ৭ দিন প্রদর্শিত হবে।';

  @override
  String get post => 'প্রকাশ করুন';

  @override
  String get noNotices => 'বর্তমানে কোনো বিজ্ঞপ্তি নেই।';

  @override
  String noticeUntil(String day) {
    return '$day পর্যন্ত';
  }

  @override
  String get auditBody =>
      'ভূমিকা ও সেটিংসের প্রতিটি পরিবর্তনের রেকর্ড, সাম্প্রতিকগুলো আগে। গোপনীয়তার জন্য অ্যাকাউন্ট কোড দিয়ে দেখানো হয়; নাম শুধু জামাতের ভেতরে সংরক্ষিত থাকে।';

  @override
  String get noLog => 'এখনো কোনো পরিবর্তন হয়নি।';

  @override
  String get actionBootstrap => 'প্রথম পরিচালক হিসেবে নিযুক্ত হয়েছেন';

  @override
  String actionGrant(String role, String target) {
    return '$target-কে $role হিসেবে নিযুক্ত করেছেন';
  }

  @override
  String actionRevoke(String role, String target) {
    return '$target-কে $role পদ থেকে অপসারণ করেছেন';
  }

  @override
  String actionSettings(String detail) {
    return 'সেটিংস পরিবর্তন করেছেন: $detail';
  }

  @override
  String get system => 'সার্ভার';

  @override
  String get deleted => 'মুছে ফেলা অ্যাকাউন্ট';

  @override
  String get language => 'English';

  @override
  String get refresh => 'হালনাগাদ করুন';

  @override
  String get noKeychainTitle => 'কোনো কি-চেইন পাওয়া যায়নি';

  @override
  String get noKeychainBody =>
      'আমল মুহাসাবাহ আপনার ১২টি শব্দ সিস্টেমের কি-চেইনে সংরক্ষণ করে, কিন্তু কোনো কি-চেইন চালু নেই। লিনাক্সে GNOME Keyring অথবা KWallet ইনস্টল ও চালু করে অ্যাপটি পুনরায় খুলুন।';
}
