<?php

namespace Tests\Feature;

use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Illuminate\Support\Facades\Hash;
use Laravel\Sanctum\Sanctum;
use Tests\TestCase;

class AuthApiTest extends TestCase
{
    use RefreshDatabase;

    public function test_registrasi_dengan_data_valid_menerbitkan_token(): void
    {
        $this->postJson('/api/auth/register', [
            'name' => 'Fajar Nugroho',
            'email' => 'fajar@example.com',
            'password' => 'rahasia123',
            'password_confirmation' => 'rahasia123',
        ])
            ->assertStatus(201)
            ->assertJsonStructure(['data' => ['pengguna' => ['id', 'email', 'peran'], 'token']]);

        $this->assertDatabaseHas('users', ['email' => 'fajar@example.com', 'peran' => 'mahasiswa']);
    }

    public function test_login_berhasil_mengembalikan_token(): void
    {
        User::factory()->create(['email' => 'admin@unsoed.ac.id', 'peran' => 'admin']);

        $this->postJson('/api/auth/login', [
            'email' => 'admin@unsoed.ac.id',
            'password' => 'password',
        ])
            ->assertStatus(200)
            ->assertJsonStructure(['data' => ['token']]);
    }

    public function test_login_gagal_dengan_kata_sandi_salah(): void
    {
        User::factory()->create(['email' => 'admin@unsoed.ac.id']);

        $this->postJson('/api/auth/login', [
            'email' => 'admin@unsoed.ac.id',
            'password' => 'salah-salah',
        ])
            ->assertStatus(401)
            ->assertJson(['sukses' => false]);
    }

    public function test_login_mencatat_terakhir_login(): void
    {
        $pengguna = User::factory()->create(['email' => 'budi@example.com']);

        $this->postJson('/api/auth/login', [
            'email' => 'budi@example.com',
            'password' => 'password',
        ])->assertStatus(200);

        $this->assertNotNull($pengguna->fresh()->terakhir_login);
    }

    public function test_profil_menolak_permintaan_tanpa_token(): void
    {
        $this->getJson('/api/auth/profil')->assertStatus(401);
    }

    public function test_token_mahasiswa_hasil_login_ditolak_saat_menulis(): void
    {
        User::factory()->create(['email' => 'mhs@example.com', 'peran' => 'mahasiswa']);

        $token = $this->postJson('/api/auth/login', [
            'email' => 'mhs@example.com',
            'password' => 'password',
        ])->json('data.token');

        $this->withToken($token)
            ->postJson('/api/mahasiswa', ['nama' => 'Percobaan'])
            ->assertStatus(403);
    }

    public function test_ubah_password_dengan_kata_sandi_lama_yang_benar(): void
    {
        $pengguna = User::factory()->create();
        Sanctum::actingAs($pengguna, ['mahasiswa:baca']);

        $this->putJson('/api/auth/password', [
            'password_lama' => 'password',
            'password' => 'baru12345',
            'password_confirmation' => 'baru12345',
        ])->assertStatus(200);

        $this->assertTrue(Hash::check('baru12345', $pengguna->fresh()->password));
    }

    public function test_ubah_password_ditolak_jika_kata_sandi_lama_salah(): void
    {
        Sanctum::actingAs(User::factory()->create(), ['mahasiswa:baca']);

        $this->putJson('/api/auth/password', [
            'password_lama' => 'bukan-yang-lama',
            'password' => 'baru12345',
            'password_confirmation' => 'baru12345',
        ])->assertStatus(422);
    }
}
