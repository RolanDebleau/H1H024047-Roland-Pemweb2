<?php

use App\Http\Controllers\Api\MahasiswaController;
use App\Http\Controllers\Api\MatakuliahController;
use App\Http\Controllers\Api\ProgramStudiController;
use Illuminate\Support\Facades\Route;

Route::get('/status', function () {
    return response()->json([
        'sukses' => true,
        'pesan' => 'API Pemweb II aktif',
        'waktu' => now()->toIso8601String(),
    ]);
});

Route::apiResource('mahasiswa', MahasiswaController::class);

// Tugas 1: CRUD matakuliah (nama rute diberi awalan agar tidak bentrok dengan rute web)
Route::apiResource('matakuliah', MatakuliahController::class)->names('api.matakuliah');

// Tugas 2: daftar mahasiswa pada satu program studi
Route::get('/program-studi/{programStudi}/mahasiswa', [ProgramStudiController::class, 'mahasiswa'])
    ->name('api.program-studi.mahasiswa');
