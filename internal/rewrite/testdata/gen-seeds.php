<?php
// Makes the seeds of the internal/rewrite tests with PHP's own
// serialize(), so that the expected bytes are PHP's and not the code
// under test's (M-003 test design, AC-06). CI does not run PHP: the
// outputs are committed next to this script. Run it from this folder:
//
//	php gen-seeds.php
//
// It writes:
//   cases/<name>.in     a serialized value as PHP writes it
//   cases/<name>.want   the value after the rules of cases.json, as PHP
//                       serializes the changed structure
//   cases.json          the rules of each case: a field path and its
//                       replacement ("empty", or "prefix" plus a text
//                       put before each old string)
//   unreadable/<name>.ser  values that cannot be read whole (D-05)
//
// All values are synthetic.

error_reporting(E_ALL & ~E_DEPRECATED);

enum Suit: string { case Hearts = 'H'; }

class Holder { private $secret = 'p'; protected $guarded = 'q'; public $open = 'r'; }

// Serializable only: PHP writes it with the C: token.
class Legacy implements Serializable {
    public $data = 'x';
    public function serialize() { return 'raw;data}'; }
    public function unserialize($s) { $this->data = $s; }
}

// apply changes each string that the path names, as the rewriter does:
// "*" names each element; a string on the path that holds a serialized
// value is read again (WordPress's double serialization).
function apply(&$v, array $segs, string $mode, string $with): void {
    if (count($segs) === 0) {
        if (is_string($v)) {
            $v = $mode === 'empty' ? '' : $with . $v;
        }
        return;
    }
    if (is_string($v)) {
        $inner = @unserialize($v);
        if ($inner === false && $v !== 'b:0;') {
            return;
        }
        apply($inner, $segs, $mode, $with);
        $v = serialize($inner);
        return;
    }
    if (!is_array($v)) {
        return;
    }
    $seg = array_shift($segs);
    foreach (array_keys($v) as $k) {
        if ($seg === '*' || (string)$k === $seg) {
            apply($v[$k], $segs, $mode, $with);
        }
    }
}

$attachment = [
    'width' => 1200,
    'height' => 800,
    'file' => '2026/11/kcnry-photo.jpg',
    'filesize' => 204800,
    'sizes' => [
        'thumbnail' => ['file' => 'kcnry-photo-150x150.jpg', 'width' => 150, 'height' => 150,
            'mime-type' => 'image/jpeg', 'filesize' => 5120],
        'medium' => ['file' => 'kcnry-photo-300x200.jpg', 'width' => 300, 'height' => 200,
            'mime-type' => 'image/jpeg', 'filesize' => 15360],
    ],
    'image_meta' => [
        'aperture' => '2.8',
        'credit' => 'Rcnry Credit Zoë',
        'camera' => 'KCNRY-CAM 1',
        'caption' => "Rcnry caption with \"quotes\"; and a } brace\nand a line",
        'created_timestamp' => '1700000000',
        'copyright' => '© Rcnry Copyright',
        'focal_length' => '35',
        'iso' => '200',
        'shutter_speed' => '0.004',
        'title' => 'Rcnry Title 日本',
        'orientation' => '1',
        'keywords' => ['rcnry-kw-one', 'rcnry-kw-two'],
    ],
];
$imageMetaRules = [];
foreach (['credit', 'copyright', 'caption', 'title'] as $f) {
    $imageMetaRules[] = ['path' => "image_meta.$f", 'replace' => 'empty', 'with' => ''];
}
$imageMetaRules[] = ['path' => 'image_meta.keywords.*', 'replace' => 'empty', 'with' => ''];

$admins = ['rcnry_admin', "rcnry_o'brien", 'rcnry_back\\slash', 'rcnry_zoë'];
$adminRules = [['path' => '*', 'replace' => 'prefix', 'with' => 'new-é-']];

$o = new stdClass;
$o->name = 'kcnry-object';
$shared = ['x' => 'y'];
$references = [
    'name' => 'rcnry-name',
    'first' => $o,
    'again' => $o,
    'ref' => &$shared,
    'same' => &$shared,
    'tail' => 'kcnry-tail',
];

$cases = [
    'scalars' => [
        [
            'null' => null, 'yes' => true, 'no' => false, 'int' => -42, 'big' => PHP_INT_MAX,
            'half' => 1.5, 'nan' => NAN, 'inf' => INF, 'ninf' => -INF, 'nzero' => -0.0,
            'tenth' => 0.1, 'huge' => 1e300,
            'tricky' => "a \"quoted\"; s:3:\"x\"; } {\n\r\0 end",
            's' => 'rcnry-string',
            'multi' => 'Zoë 日本 🙂',
            7 => 'int key',
        ],
        [['path' => 's', 'replace' => 'prefix', 'with' => '新-"; ']],
    ],
    'nested' => [
        [
            'a' => ['b' => ['c' => 'rcnry-deep', 'd' => 'kcnry-deep'], 'list' => [1, 2, 3]],
            'object' => new Holder,
            'enum' => Suit::Hearts,
            'empty' => [],
        ],
        [['path' => 'a.b.c', 'replace' => 'prefix', 'with' => 'new-']],
    ],
    'references' => [
        $references,
        [['path' => 'name', 'replace' => 'prefix', 'with' => 'longer-new-']],
    ],
    'site-admins' => [$admins, $adminRules],
    'site-admins-empty' => [$admins, [['path' => '*', 'replace' => 'empty', 'with' => '']]],
    'attachment' => [$attachment, $imageMetaRules],
    'missing-path' => [$attachment, [['path' => 'image_meta.nothing', 'replace' => 'empty', 'with' => '']]],
    'int-key-path' => [$admins, [['path' => '2', 'replace' => 'prefix', 'with' => 'x']]],
];

@mkdir(__DIR__ . '/cases');
@mkdir(__DIR__ . '/unreadable');
$manifest = [];
foreach ($cases as $name => [$value, $rules]) {
    $in = serialize($value);
    $copy = unserialize($in);
    foreach ($rules as $r) {
        apply($copy, explode('.', $r['path']), $r['replace'], $r['with']);
    }
    file_put_contents(__DIR__ . "/cases/$name.in", $in);
    file_put_contents(__DIR__ . "/cases/$name.want", serialize($copy));
    $manifest[] = ['name' => $name, 'rules' => $rules];
}

// Double serialization: WordPress stores a string that looks serialized
// as a serialized string (maybe_serialize), so both lengths change.
foreach (['attachment-double' => [$attachment, $imageMetaRules], 'site-admins-double' => [$admins, $adminRules]]
         as $name => [$value, $rules]) {
    $in = serialize(serialize($value));
    $copy = $value;
    foreach ($rules as $r) {
        apply($copy, explode('.', $r['path']), $r['replace'], $r['with']);
    }
    file_put_contents(__DIR__ . "/cases/$name.in", $in);
    file_put_contents(__DIR__ . "/cases/$name.want", serialize(serialize($copy)));
    $manifest[] = ['name' => $name, 'rules' => $rules];
}

// S: strings (escaped bytes) are never written by serialize(), but
// unserialize() reads them: hand-made, checked by PHP below.
$sIn = 'a:2:{i:0;S:5:"\61b\5cc\22";i:1;s:5:"rcnry";}';
$sWant = 'a:2:{i:0;S:5:"\61b\5cc\22";i:1;s:9:"new-rcnry";}';
if (unserialize($sIn) !== ['ab\\c"', 'rcnry'] || unserialize($sWant) !== ['ab\\c"', 'new-rcnry']) {
    fwrite(STDERR, "the S: seed does not read back\n");
    exit(1);
}
file_put_contents(__DIR__ . '/cases/s-escaped.in', $sIn);
file_put_contents(__DIR__ . '/cases/s-escaped.want', $sWant);
$manifest[] = ['name' => 's-escaped', 'rules' => [['path' => '1', 'replace' => 'prefix', 'with' => 'new-']]];

// The deepest nesting that PHP's default unserialize_max_depth (4096)
// reads: readable, unchanged with no rule.
$depth = fn(int $n) => str_repeat('a:1:{i:0;', $n) . 'N;' . str_repeat('}', $n);
if (@unserialize($depth(4096)) === false || @unserialize($depth(4097)) !== false) {
    fwrite(STDERR, "PHP's depth limit is not 4096\n");
    exit(1);
}
file_put_contents(__DIR__ . '/cases/depth-4096.in', $depth(4096));
file_put_contents(__DIR__ . '/cases/depth-4096.want', $depth(4096));
$manifest[] = ['name' => 'depth-4096', 'rules' => []];

file_put_contents(__DIR__ . '/cases.json', json_encode($manifest, JSON_PRETTY_PRINT | JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES) . "\n");

// Values that cannot be read whole (D-05).
$good = serialize($admins);
$unreadable = [
    // A length in characters, not bytes (charset conversions, Trac #39811).
    'length-in-characters' => str_replace('s:10:"rcnry_zoë"', 's:9:"rcnry_zoë"', $good),
    'length-too-long' => str_replace('s:11:"rcnry_admin"', 's:12:"rcnry_admin"', $good),
    'unknown-token' => 'a:2:{i:0;s:5:"rcnry";i:1;X:1;}',
    'c-object' => serialize(['credit' => new Legacy]),
    'data-after-the-end' => $good . 'rcnry',
    'truncated' => substr($good, 0, -2),
    'depth-4097' => $depth(4097),
    'plain-text' => 'rcnry plain text',
    // A double-serialized value whose inner length is wrong, with the
    // outer length right.
    'double-inner-length' => serialize(str_replace('s:11:"rcnry_admin"', 's:10:"rcnry_admin"', $good)),
];
if (!str_contains($unreadable['c-object'], 'C:6:"Legacy"')) {
    fwrite(STDERR, "PHP did not write the C: token\n");
    exit(1);
}
foreach ($unreadable as $name => $v) {
    if ($v === $good || $name !== 'data-after-the-end' && $name !== 'c-object' && @unserialize($v) !== false && $name !== 'double-inner-length') {
        fwrite(STDERR, "$name reads in PHP\n");
        exit(1);
    }
    file_put_contents(__DIR__ . "/unreadable/$name.ser", $v);
}

// The string-leaf walk of the sweep (M-004 T-04, AC-05). It writes:
//   walk/<name>.in      a serialized value as PHP writes it
//   walk/<name>.leaves  JSON: each string leaf, in the order of the value,
//                       as [name, string]: the name is its array key or
//                       property name, an integer key in decimal, and ""
//                       for a value that is a string itself; a string
//                       that WordPress reads as serialized is no leaf, its
//                       own leaves are
//   walk/<name>.want    the value after the changes of walk.json, as PHP
//                       serializes the changed structure
//   walk.json           the changes of each case: "replace", a map from an
//                       old string to its new one, and "empty", the names
//                       whose strings are emptied

// is_ser is WordPress's is_serialized($data, true).
function is_ser($data): bool {
    if (!is_string($data)) {
        return false;
    }
    $data = trim($data);
    if ($data === 'N;') {
        return true;
    }
    if (strlen($data) < 4 || $data[1] !== ':') {
        return false;
    }
    $last = substr($data, -1);
    if ($last !== ';' && $last !== '}') {
        return false;
    }
    $token = $data[0];
    switch ($token) {
        case 's':
            return substr($data, -2, 1) === '"';
        case 'a':
        case 'O':
        case 'E':
            return (bool)preg_match("/^{$token}:[0-9]+:/s", $data);
        case 'b':
        case 'i':
        case 'd':
            return (bool)preg_match("/^{$token}:[0-9.E+-]+;\$/", $data);
    }
    return false;
}

function walk(&$v, string $name, array $replace, array $empty, array &$leaves): void {
    if (is_string($v)) {
        if (is_ser($v)) {
            $inner = @unserialize($v);
            if ($inner !== false || $v === 'b:0;') {
                walk($inner, $name, $replace, $empty, $leaves);
                $v = serialize($inner);
                return;
            }
        }
        $leaves[] = [$name, $v];
        if (in_array($name, $empty, true)) {
            $v = '';
        } elseif (array_key_exists($v, $replace)) {
            $v = $replace[$v];
        }
        return;
    }
    if (is_array($v)) {
        foreach (array_keys($v) as $k) {
            walk($v[$k], (string)$k, $replace, $empty, $leaves);
        }
        return;
    }
    if (is_object($v)) {
        foreach (array_keys(get_object_vars($v)) as $k) {
            walk($v->$k, (string)$k, $replace, $empty, $leaves);
        }
    }
}

$settingsObject = new stdClass;
$settingsObject->city = 'Scnryville';
$settingsObject->zip = '20121';
$settings = [
    'api_key' => 'Scnry-key-77',
    'from_email' => 'jane.scnry@scnry-shop.com',
    'host' => '127.0.0.1',
    'port' => 587,
    'note' => "it's a \"quoted\" \\ back\nslash; call +39 312 345 6789",
    'contacts' => [
        ['name' => 'Kcnry Ann', 'phone' => '+39 312 345 6789'],
        ['name' => 'Zoë 日本', 'phone' => '5550100'],
    ],
    'enabled' => true,
    'ratio' => 0.5,
    'none' => null,
    7 => 'int key',
    'address' => $settingsObject,
];
$settingsChanges = [
    'replace' => [
        'jane.scnry@scnry-shop.com' => 'maria.rossi.k7q2@example.com',
        "it's a \"quoted\" \\ back\nslash; call +39 312 345 6789" => "it's a \"quoted\" \\ back\nslash; call +39 398 102 7741",
        '+39 312 345 6789' => '+39 398 102 7741',
        '5550100' => '8302914',
    ],
    'empty' => ['api_key', 'city'],
];
$walkCases = [
    'plugin-settings' => [serialize($settings), $settings, $settingsChanges],
    'plugin-settings-double' => [serialize(serialize($settings)), $settings, $settingsChanges],
    'signups-meta' => [
        serialize(['add_to_blog' => 2, 'new_role' => 'subscriber', 'invited_by' => 'scnry.inviter@scnry-mail.com']),
        ['add_to_blog' => 2, 'new_role' => 'subscriber', 'invited_by' => 'scnry.inviter@scnry-mail.com'],
        ['replace' => ['scnry.inviter@scnry-mail.com' => 'user-q3vk@example.com'], 'empty' => []],
    ],
    'string-root' => [serialize('jane.scnry@scnry-shop.com'), 'jane.scnry@scnry-shop.com',
        ['replace' => ['jane.scnry@scnry-shop.com' => 'maria.rossi.k7q2@example.com'], 'empty' => []]],
];
@mkdir(__DIR__ . '/walk');
$walkManifest = [];
foreach ($walkCases as $name => [$in, $value, $changes]) {
    $leaves = [];
    $copy = $in;
    walk($copy, '', $changes['replace'], $changes['empty'], $leaves);
    if (@unserialize($copy) === false) {
        fwrite(STDERR, "walk $name: the changed value does not read back\n");
        exit(1);
    }
    file_put_contents(__DIR__ . "/walk/$name.in", $in);
    file_put_contents(__DIR__ . "/walk/$name.want", $copy);
    file_put_contents(__DIR__ . "/walk/$name.leaves", json_encode($leaves, JSON_PRETTY_PRINT | JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES) . "\n");
    $walkManifest[] = ['name' => $name] + $changes;
}
file_put_contents(__DIR__ . '/walk.json', json_encode($walkManifest, JSON_PRETTY_PRINT | JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES) . "\n");
