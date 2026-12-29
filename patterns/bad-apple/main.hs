import Control.Concurrent (threadDelay)
import GHC.Clock (getMonotonicTimeNSec)
import System.IO
import Text.Printf (printf)
import Text.Read (readMaybe)
import System.Environment (getEnv)
import Data.List
import qualified Data.Array as A
import qualified Data.ByteString as B

fps      = 30
-- 24x40 resolution = 960px
cols = 24
rows = 40
consecutive = cols * rows

type Time     = Int
type Pos      = (Double, Double, Double)
type Light    = Pos
type Range    = (Double, Double)
type BoundBox = (Range, Range, Range)
type Data     = B.ByteString
type Frame    = B.ByteString

splitOn :: Char -> String -> [String]
splitOn d s = case break (== d) s of
  (a, [])       -> [a]
  (a, _ : rest) -> a : splitOn d rest

parseLine :: String -> Light
parseLine line = (read x, read y, read z)
  where _:x:y:z:_ = splitOn ',' line

first  (x, y, z) = x
second (x, y, z) = y
third  (x, y, z) = z
boundbox :: [Light] -> BoundBox
boundbox lights = ((minimum xs, maximum xs),
                   (minimum ys, maximum ys),
                   (minimum zs, maximum zs))
  where
    xs = map first  lights
    ys = map second lights
    zs = map third  lights

loadPositions :: IO [Light]
loadPositions = do
  path <- getEnv "JELKA_POSITIONS"
  contents <- readFile path
  return $ map parseLine $ lines contents

-- x in x0, x1 -> range(0, 1) -> clamp values outside to ends
ars :: Range -> Double -> Double
ars (x0, x1) x
   | x <= x0   = 0
   | x >= x1   = 1
   | otherwise = (x - x0) / (x1 - x0)

getValue :: Frame -> Int -> Int -> Int
getValue frame hor ver = fromIntegral $ B.index frame (ver * cols + hor)

color :: BoundBox -> Frame -> Light -> String
color (rx, ry, rz) fr (x, y, z) = printf "%02x%02x%02x" v v v
  where
    hor = min (cols - 1) $ floor ((fromIntegral cols) * (ars rx x))     :: Int
    ver = min (rows   - 1) $ floor ((fromIntegral rows  ) * (1 - ars rz z)) :: Int
    v = getValue fr hor ver

getFrameData :: Int -> Data -> Frame
getFrameData k raw = B.take consecutive (B.drop (k * consecutive) raw)

frame :: BoundBox -> Frame -> [Light] -> String
frame bb fr ps = '#' : concatMap (color bb fr) ps

nowNs :: IO Int
nowNs = fromIntegral <$> getMonotonicTimeNSec

loop :: Data -> BoundBox -> [Light] -> Int -> IO ()
loop raw bb ps n = do
  start <- nowNs
  let go prev = do
        now <- nowNs
        let t = (now - start) * fps `div` 1000000000
        if t >= n
          then return ()
          else if t == prev
            then do
              -- same frame as last time: sleep until the next boundary
              let next = start + (t + 1) * 1000000000 `div` fps
              threadDelay (max 1 ((next - now) `div` 1000))
              go prev
            else do
              putStrLn (frame bb (getFrameData t raw) ps)
              hFlush stdout
              go t
  go (-1)

main :: IO ()
main = do
  -- frames <- loadFrames
  ps     <- loadPositions
  frames <- B.readFile "frames.raw"
  let ledCount = length ps
  let bb       = boundbox ps
  let n        = B.length frames `div` consecutive

  hSetBuffering stdout (BlockBuffering Nothing)
  putStrLn $ "#{\"version\": 0, \"led_count\": " ++ show ledCount ++ ", \"fps\": " ++ show fps ++ "}"
  hFlush stdout
  loop frames bb ps n
