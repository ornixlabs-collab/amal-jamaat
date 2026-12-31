/// What the server sends, as plain read-only values.
library;

DateTime _time(Object? v) => DateTime.parse(v as String);

enum PlatformRole {
  owner,
  deputy;

  static PlatformRole? parse(Object? v) => switch (v) {
        'owner' => owner,
        'deputy' => deputy,
        _ => null,
      };
}

class Me {
  const Me(this.accountId, this.roles);

  factory Me.fromJson(Map<String, dynamic> j) => Me(
        j['account_id'] as String,
        {for (final r in (j['platform_roles'] as List? ?? const [])) ?PlatformRole.parse(r)},
      );

  final String accountId;
  final Set<PlatformRole> roles;

  bool get isOwner => roles.contains(PlatformRole.owner);
  bool get isStaff => roles.isNotEmpty;
}

class Score {
  const Score(this.done, this.total);

  factory Score.fromJson(Object? j) {
    final m = j as Map<String, dynamic>? ?? const {};
    return Score(m['done'] as int? ?? 0, m['total'] as int? ?? 0);
  }

  final int done;
  final int total;

  /// Whole percent, or null when there was nothing to do.
  int? get percent => total == 0 ? null : (done * 100 / total).round();
}

class GroupNode {
  const GroupNode({required this.id, required this.name, required this.parentId, required this.frozen, required this.members, this.depth = 0});

  factory GroupNode.fromJson(Map<String, dynamic> j) => GroupNode(
        id: j['id'] as String,
        name: j['name'] as String,
        parentId: (j['parent_id'] as String?) ?? '',
        frozen: j['frozen'] as bool? ?? false,
        members: j['members'] as int? ?? 0,
      );

  final String id;
  final String name;
  final String parentId;
  final bool frozen;
  final int members;
  final int depth;

  GroupNode atDepth(int d) => GroupNode(id: id, name: name, parentId: parentId, frozen: frozen, members: members, depth: d);
}

/// Orders groups as a tree: each group followed by its sub-groups, names in
/// order at each level. A group whose parent is missing counts as a root.
List<GroupNode> treeOrder(List<GroupNode> groups) {
  final ids = {for (final g in groups) g.id};
  final children = <String, List<GroupNode>>{};
  for (final g in groups) {
    final parent = ids.contains(g.parentId) ? g.parentId : '';
    children.putIfAbsent(parent, () => []).add(g);
  }
  for (final list in children.values) {
    list.sort((a, b) => a.name.toLowerCase().compareTo(b.name.toLowerCase()));
  }
  final out = <GroupNode>[];
  void walk(String parent, int depth) {
    for (final g in children[parent] ?? const <GroupNode>[]) {
      out.add(g.atDepth(depth));
      walk(g.id, depth + 1);
    }
  }

  walk('', 0);
  return List.unmodifiable(out);
}

class PlatformSettings {
  const PlatformSettings({
    required this.signupMode,
    required this.topLevelCreators,
    required this.reminderLimit,
    required this.reportKeepDays,
    required this.deputyEveryday,
    required this.deputyGroups,
    required this.deputyAdmins,
  });

  factory PlatformSettings.fromJson(Map<String, dynamic> j) => PlatformSettings(
        signupMode: j['signup_mode'] as String,
        topLevelCreators: j['top_level_creators'] as String,
        reminderLimit: j['reminder_limit'] as int,
        reportKeepDays: j['report_keep_days'] as int,
        deputyEveryday: j['deputy_everyday'] as bool,
        deputyGroups: j['deputy_groups'] as bool,
        deputyAdmins: j['deputy_admins'] as bool,
      );

  final String signupMode;
  final String topLevelCreators;
  final int reminderLimit;
  final int reportKeepDays;
  final bool deputyEveryday;
  final bool deputyGroups;
  final bool deputyAdmins;

  PlatformSettings copyWith({
    String? signupMode,
    String? topLevelCreators,
    int? reminderLimit,
    int? reportKeepDays,
    bool? deputyEveryday,
    bool? deputyGroups,
    bool? deputyAdmins,
  }) =>
      PlatformSettings(
        signupMode: signupMode ?? this.signupMode,
        topLevelCreators: topLevelCreators ?? this.topLevelCreators,
        reminderLimit: reminderLimit ?? this.reminderLimit,
        reportKeepDays: reportKeepDays ?? this.reportKeepDays,
        deputyEveryday: deputyEveryday ?? this.deputyEveryday,
        deputyGroups: deputyGroups ?? this.deputyGroups,
        deputyAdmins: deputyAdmins ?? this.deputyAdmins,
      );

  Map<String, dynamic> toJson() => {
        'signup_mode': signupMode,
        'top_level_creators': topLevelCreators,
        'reminder_limit': reminderLimit,
        'report_keep_days': reportKeepDays,
        'deputy_everyday': deputyEveryday,
        'deputy_groups': deputyGroups,
        'deputy_admins': deputyAdmins,
      };
}

class Notice {
  const Notice(this.id, this.title, this.body, this.until);

  factory Notice.fromJson(Map<String, dynamic> j) =>
      Notice(j['id'] as String, j['title'] as String, j['body'] as String? ?? '', _time(j['until']));

  final String id;
  final String title;
  final String body;
  final DateTime until;
}

class RoleHolder {
  const RoleHolder(this.accountId, this.role, this.displayName, this.givenBy, this.givenAt);

  factory RoleHolder.fromJson(Map<String, dynamic> j) => RoleHolder(
        j['account_id'] as String,
        PlatformRole.parse(j['role']) ?? PlatformRole.deputy,
        j['display_name'] as String? ?? '',
        j['given_by'] as String? ?? '',
        _time(j['given_at']),
      );

  final String accountId;
  final PlatformRole role;
  final String displayName;
  final String givenBy;
  final DateTime givenAt;
}

class LogEntry {
  const LogEntry(this.actorId, this.targetId, this.action, this.detail, this.at);

  factory LogEntry.fromJson(Map<String, dynamic> j) => LogEntry(
        j['actor_id'] as String? ?? '',
        j['target_id'] as String? ?? '',
        j['action'] as String,
        j['detail'] as String? ?? '',
        _time(j['at']),
      );

  final String actorId;
  final String targetId;
  final String action;
  final String detail;
  final DateTime at;
}

class MemberScore {
  const MemberScore(this.accountId, this.displayName, this.groupId, this.score, this.daysActive);

  factory MemberScore.fromJson(Map<String, dynamic> j) => MemberScore(
        j['account_id'] as String,
        j['display_name'] as String? ?? '',
        j['group_id'] as String? ?? '',
        Score.fromJson(j['score']),
        j['days_active'] as int? ?? 0,
      );

  final String accountId;
  final String displayName;
  final String groupId;
  final Score score;
  final int daysActive;
}

class SubGroupScore {
  const SubGroupScore(this.id, this.name, this.members, this.score);

  factory SubGroupScore.fromJson(Map<String, dynamic> j) =>
      SubGroupScore(j['id'] as String, j['name'] as String, j['members'] as int? ?? 0, Score.fromJson(j['score']));

  final String id;
  final String name;
  final int members;
  final Score score;
}

class GroupReport {
  const GroupReport(this.score, this.members, this.subGroups);

  factory GroupReport.fromJson(Map<String, dynamic> j) => GroupReport(
        Score.fromJson(j['score']),
        [for (final m in j['members'] as List? ?? const []) MemberScore.fromJson(m as Map<String, dynamic>)],
        [for (final s in j['sub_groups'] as List? ?? const []) SubGroupScore.fromJson(s as Map<String, dynamic>)],
      );

  final Score score;
  final List<MemberScore> members;
  final List<SubGroupScore> subGroups;
}

class Invite {
  const Invite(this.code, this.expiresAt);

  final String code;
  final DateTime expiresAt;
}
