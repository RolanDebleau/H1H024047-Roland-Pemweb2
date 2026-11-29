<?php

namespace Tests\Feature;

use App\Models\Mahasiswa;
use App\Models\Matakuliah;
use App\Models\ProgramStudi;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Tests\TestCase;

class MahasiswaWebTest extends TestCase
{
    use RefreshDatabase;

    public function test_detail_web_tidak_ditemukan_mengembalikan_404(): void
    {
        $this->get('/mahasiswa-data/999999')->assertStatus(404);
    }

    public function test_relasi_many_to_many_menyimpan_nilai_pada_pivot(): void
    {
        $prodi = ProgramStudi::create(['kode' => 'TK', 'nama' => 'Teknik Komputer', 'jenjang' => 'S1']);
        $mahasiswa = Mahasiswa::factory()->create(['program_studi_id' => $prodi->id]);
        $mk = Matakuliah::create(['kode' => 'TK998', 'nama' => 'Basis Data Uji', 'sks' => 3, 'semester' => 3]);

        $mahasiswa->matakuliah()->attach($mk->id, ['nilai' => 'AB']);

        $this->assertDatabaseHas('mahasiswa_matakuliah', [
            'mahasiswa_id' => $mahasiswa->id,
            'matakuliah_id' => $mk->id,
            'nilai' => 'AB',
        ]);
    }

    public function test_halaman_detail_menampilkan_matakuliah_dan_nilai(): void
    {
        $prodi = ProgramStudi::create(['kode' => 'TK', 'nama' => 'Teknik Komputer', 'jenjang' => 'S1']);
        $mahasiswa = Mahasiswa::factory()->create(['program_studi_id' => $prodi->id]);
        $mk = Matakuliah::create(['kode' => 'TK997', 'nama' => 'Struktur Data Uji', 'sks' => 3, 'semester' => 2]);
        $mahasiswa->matakuliah()->attach($mk->id, ['nilai' => 'BC']);

        $this->get('/mahasiswa-data/' . $mahasiswa->id)
            ->assertStatus(200)
            ->assertSee('Struktur Data Uji')
            ->assertSee('BC');
    }
}
