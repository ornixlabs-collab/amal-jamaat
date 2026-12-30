<?php

/**
 * The phone app's own Jamaat code against a live server (see e2e.sh):
 * restore the Owner, open a group, join with the invite on a second key,
 * sync a tick both ways, read the reports and the view log, then leave.
 * Runs inside the app (APP_DIR) with an in-memory database and keystore.
 */

use App\Models\AmalItem;
use App\Models\Setting;
use App\Services\AmalLogger;
use App\Services\Jamaat\JamaatAccount;
use App\Services\Jamaat\JamaatGroups;
use App\Services\Jamaat\JamaatPlatform;
use App\Services\Jamaat\JamaatSync;
use Carbon\CarbonImmutable;
use Illuminate\Support\Facades\Artisan;
use Illuminate\Support\Facades\DB;
use Native\Mobile\Facades\SecureStorage;

require getcwd().'/vendor/autoload.php';
$app = require getcwd().'/bootstrap/app.php';
$app->make(Illuminate\Contracts\Console\Kernel::class)->bootstrap();

config([
    'database.connections.e2e' => ['driver' => 'sqlite', 'database' => ':memory:', 'prefix' => '', 'foreign_key_constraints' => true],
    'amal.jamaat_url' => getenv('E2E_BASE_URL'),
]);
DB::setDefaultConnection('e2e');
Artisan::call('migrate', ['--force' => true]);
SecureStorage::swap(new class
{
    public array $items = [];

    public function set(string $key, ?string $value, mixed $accessibility = null): bool
    {
        if ($value === null) {
            unset($this->items[$key]);
        } else {
            $this->items[$key] = $value;
        }

        return true;
    }

    public function get(string $key): ?string
    {
        return $this->items[$key] ?? null;
    }
});

$step = function (string $what, bool $ok, string $detail = ''): void {
    echo ($ok ? '  ok   ' : '  FAIL ').$what.($detail === '' ? '' : ' ('.$detail.')').PHP_EOL;
    if (! $ok) {
        exit(1);
    }
};

$account = app(JamaatAccount::class);
$groups = app(JamaatGroups::class);
$platform = app(JamaatPlatform::class);
$sync = app(JamaatSync::class);

// 1. The Owner restores the account from the keygen words.
$account->restoreKey((string) getenv('E2E_OWNER_WORDS'));
$step('owner restores and signs in', $platform->roles() === ['owner']);
$step('platform settings load', ($platform->settings()['signup_mode'] ?? '') === 'invite');
$name = 'App E2E '.date('His');
$platform->createGroup($name, '');
$group = collect($platform->allGroups())->firstWhere('name', $name);
$step('owner opens a group', $group !== null);
$platform->postNotice('E2E notice', '', CarbonImmutable::now()->addDay()->utc()->toIso8601ZuluString());
$step('notice posted and listed', collect($groups->notices())->contains('title', 'E2E notice'));
$account->call('POST', '/v1/groups/'.$group['id'].'/items', ['name' => 'Fajr', 'kind' => 'check', 'target' => 1, 'schedule' => 'daily', 'required' => true, 'key' => 'fajr', 'category' => 'fard_salah']);
$invite = $groups->createInvite($group['id']);
$step('invite code made', strlen($invite['code']) >= 10, $invite['code']);
$ownerWords = $account->phrase()->words();

// 2. A new phone joins with the invite; the group's Fajr links to its own.
$account->forget();
Setting::put(JamaatSync::JOINED_AT, null);
$needsPhrase = $groups->join($invite['code'], 'Ali');
$step('member joins with the invite', $needsPhrase === true);
$fajr = AmalItem::query()->where('key', 'fajr')->sole();
$step('group Fajr linked to the phone\'s Fajr', $fajr->remote_id !== null);
$step('member lists the group', collect($groups->mine())->contains('name', $name));
$memberWords = $account->phrase()->words();
$memberId = $account->call('GET', '/v1/me')['account_id'];

// 3. A tick on the phone reaches the server.
app(AmalLogger::class)->complete($fajr, CarbonImmutable::today());
DB::table('daily_logs')->update(['updated_at' => now()->addSecond()]);
$sync->run();

// 4. The Owner reads the member's day; the member sees who looked.
$account->restoreKey($ownerWords);
$today = CarbonImmutable::today()->toDateString();
$day = $groups->dayReport($memberId, $today);
$step('owner reads the member\'s day with the tick', $day['score']['done'] === 1, json_encode($day['score']));
$report = $groups->groupReport($group['id'], $today, $today);
$step('group report counts it', $report['score']['done'] === 1);
$account->restoreKey($memberWords);
$views = $groups->views();
$step('member sees the owner opened the report', ($views[0]['role'] ?? '') === 'owner');

// 5. Leaving the last group deletes the account and forgets it here.
$deleted = $groups->leave($group['id']);
$step('leaving the last group deletes the account', $deleted && ! $account->hasKey() && $fajr->fresh()->remote_id === null);

$account->restoreKey($ownerWords);
$account->call('DELETE', '/v1/groups/'.$group['id']);
echo "  app e2e: all steps passed\n";
