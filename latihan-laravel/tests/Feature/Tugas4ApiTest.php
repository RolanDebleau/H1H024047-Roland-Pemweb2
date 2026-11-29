<?php

namespace Tests\Feature;

use App\Models\Mahasiswa;
use App\Models\Matakuliah;
use App\Models\ProgramStudi;
use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Laravel\Sanctum\Sanctum;
use Tests\TestCase;

class Tugas4ApiTest extends TestCase
{
    use RefreshDatabase;

    private function buatProdi(string $kode = 'TK'): ProgramStudi
    {
        return ProgramStudi::create([
            'kode' => $kode,
            'nama' => 'Prodi ' . $kode,
            'jenjang' => 'S1',
        ]);
    }

    private function masukSebagaiAdmin(): void
    {
        Sanctum::actingAs(
            User::factory()->create(['peran' => 'admin']),
            ['mahasiswa:baca', 'mahasiswa:tulis']
        );
    }

    public function test_daftar_matakuliah_mengembalikan_struktur_yang_benar(): void
    {
        Matakuliah::create(['kode' => 'TK901', 'nama' => 'Uji Satu', 'sks' => 2, 'semester' => 1]);
        Matakuliah::create(['kode' => 'TK902', 'nama' => 'Uji Dua', 'sks' => 3, 'semester' => 2]);
        $this->masukSebagaiAdmin();

        $this->getJson('/api/matakuliah')
            ->assertStatus(200)
            ->assertJsonStructure([
                'data' => ['*' => ['id', 'kode', 'nama', 'sks', 'semester']],
                'meta' => ['current_page', 'last_page', 'total'],
            ]);
    }

    public function test_membuat_matakuliah_dengan_data_valid(): void
    {
        $this->masukSebagaiAdmin();

        $this->postJson('/api/matakuliah', [
            'kode' => 'TK950',
            'nama' => 'Jaringan Komputer',
            'sks' => 3,
            'semester' => 5,
        ])->assertStatus(201);

        $this->assertDatabaseHas('matakuliahs', ['kode' => 'TK950']);
    }

    public function test_membuat_matakuliah_dengan_data_tidak_valid(): void
    {
        $this->masukSebagaiAdmin();

        $this->postJson('/api/matakuliah', ['kode' => ''])
            ->assertStatus(422)
            ->assertJson(['sukses' => false]);
    }

    public function test_daftar_mahasiswa_pada_satu_program_studi(): void
    {
        $tk = $this->buatProdi('TK');
        $inf = $this->buatProdi('IF');

        Mahasiswa::factory()->count(2)->create(['program_studi_id' => $tk->id]);
        Mahasiswa::factory()->count(1)->create(['program_studi_id' => $inf->id]);
        $this->masukSebagaiAdmin();

        $this->getJson('/api/program-studi/' . $tk->id . '/mahasiswa')
            ->assertStatus(200)
            ->assertJsonPath('meta.total', 2);
    }

    public function test_parameter_fields_membatasi_kolom_yang_tampil(): void
    {
        $prodi = $this->buatProdi();
        $mahasiswa = Mahasiswa::factory()->create(['program_studi_id' => $prodi->id]);
        $this->masukSebagaiAdmin();

        $this->getJson('/api/mahasiswa?fields=nim,nama')
            ->assertStatus(200)
            ->assertJsonPath('data.0.nama', $mahasiswa->nama)
            ->assertJsonMissingPath('data.0.email');
    }
}
