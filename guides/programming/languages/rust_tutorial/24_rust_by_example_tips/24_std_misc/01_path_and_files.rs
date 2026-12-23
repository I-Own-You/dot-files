use std::fs::{self, File, OpenOptions};
use std::io::{self, BufRead, BufReader, Write};
use std::path::Path;

fn main() -> io::Result<()> {
    // 1. Path (borrowed) and PathBuf (owned), join instead of gluing strings
    let dir = Path::new("demo_dir");
    let file = dir.join("a.txt");
    println!("{} {:?}", file.display(), file.extension());

    // 2. filesystem
    fs::create_dir_all(dir)?;
    File::create(&file)?.write_all(b"one\n")?; // create truncates an existing file
    OpenOptions::new().append(true).open(&file)?.write_all(b"two\n")?;
    println!("{}", fs::read_to_string(&file)?);

    // 3. read line by line without loading the whole file
    for line in BufReader::new(File::open(&file)?).lines() {
        println!("{}", line?);
    }

    for entry in fs::read_dir(dir)? {
        println!("{:?}", entry?.path());
    }
    fs::remove_file(&file)?;
    fs::remove_dir(dir)
}
