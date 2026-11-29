<?php

namespace Tests\Feature;

use App\Models\Mahasiswa;
use App\Models\ProgramStudi;
use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Laravel\Sanctum\Sanctum;
use Tests\TestCase;

class MahasiswaApiTest extends TestCase
{
    use RefreshDatabase;

    private function buatProdi(): ProgramStudi
    {
        return ProgramStudi::create([
            'kode' => 'TK',
            'nama' => 'Teknik Komputer',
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

    public function test_status_api_aktif_tanpa_token(): void
    {
        $this->getJson('/api/status')
            ->assertStatus(200)
            ->assertJson(['sukses' => true]);
    }

    public function test_daftar_mahasiswa_menolak_permintaan_tanpa_token(): void
    {
        $this->getJson('/api/mahasiswa')
            ->assertStatus(401)
            ->assertJson(['sukses' => false]);
    }

    public function test_daftar_mahasiswa_mengembalikan_struktur_yang_benar(): void
    {
        $prodi = $this->buatProdi();
        Mahasiswa::factory()->count(3)->create(['program_studi_id' => $prodi->id]);

        Sanctum::actingAs(User::factory()->create(), ['mahasiswa:baca']);

        $this->getJson('/api/mahasiswa')
            ->assertStatus(200)
            ->assertJsonStructure([
                'data' => ['*' => ['id', 'nim', 'nama', 'angkatan', 'ipk']],
                'meta' => ['current_page', 'last_page', 'total'],
            ]);
    }

    public function test_membuat_mahasiswa_dengan_data_valid(): void
    {
        $prodi = $this->buatProdi();
        $this->masukSebagaiAdmin();

        $this->postJson('/api/mahasiswa', [
            'program_studi_id' => $prodi->id,
            'nim' => 'H1A125010',
            'nama' => 'Gita Permata',
            'email' => 'gita@example.com',
            'angkatan' => 2025,
            'ipk' => 3.70,
        ])->assertStatus(201);

        $this->assertDatabaseHas('mahasiswas', ['nim' => 'H1A125010']);
    }

    public function test_membuat_mahasiswa_dengan_data_tidak_valid(): void
    {
        $this->masukSebagaiAdmin();

        $this->postJson('/api/mahasiswa', ['nama' => 'Ab'])
            ->assertStatus(422)
            ->assertJson(['sukses' => false]);
    }

    public function test_token_hanya_baca_tidak_boleh_membuat_mahasiswa(): void
    {
        Sanctum::actingAs(User::factory()->create(), ['mahasiswa:baca']);

        $this->postJson('/api/mahasiswa', ['nama' => 'Percobaan'])
            ->assertStatus(403);
    }

    public function test_detail_mahasiswa_tidak_ditemukan(): void
    {
        Sanctum::actingAs(User::factory()->create(), ['mahasiswa:baca']);

        $this->getJson('/api/mahasiswa/999999')
            ->assertStatus(404)
            ->assertJson(['sukses' => false]);
    }

    public function test_admin_dapat_menghapus_mahasiswa(): void
    {
        $prodi = $this->buatProdi();
        $mahasiswa = Mahasiswa::factory()->create(['program_studi_id' => $prodi->id]);
        $this->masukSebagaiAdmin();

        $this->deleteJson('/api/mahasiswa/' . $mahasiswa->id)->assertStatus(200);

        $this->assertDatabaseMissing('mahasiswas', ['id' => $mahasiswa->id]);
    }
}
