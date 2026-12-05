<?php

declare(strict_types=1);

namespace App\Support;

use PDO;

final class Database
{
    public static function connect(): PDO
    {
        $pdo = new PDO('sqlite:' . dirname(__DIR__, 2) . '/var/crud.db');
        $pdo->setAttribute(PDO::ATTR_ERRMODE, PDO::ERRMODE_EXCEPTION);
        $pdo->setAttribute(PDO::ATTR_DEFAULT_FETCH_MODE, PDO::FETCH_ASSOC);
        $pdo->exec((string) file_get_contents(dirname(__DIR__, 2) . '/schema.sql'));

        return $pdo;
    }
}
