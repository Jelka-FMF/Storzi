import Control.Concurrent (threadDelay)
import System.IO
import Text.Printf (printf)
import Text.Read (readMaybe)
import System.Environment (getEnv)
import Data.List
import qualified Data.Array as A
import qualified Data.ByteString as B

ledCount = 1000
fps      = 30
-- 24x40 resolution = 960px
consecutive = 960
horizontal  = 24
vertical    = 40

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


ars :: Range -> Double -> Double
ars (x0, x1) x = (x - x0) / (x1 - x0)

getValue :: Frame -> Int -> Int -> Int
getValue frame x y = fromIntegral $ B.index frame (x * horizontal + y)

color :: BoundBox -> Frame -> Light -> String
color (rx, ry, rz) fr (x, y, z) = printf "%02x%02x%02x" v v v
  where
    hor = round ((fromIntegral horizontal) * (ars rx x)) :: Int
    ver = round ((fromIntegral vertical  ) * (ars rz z)) :: Int
    v = getValue fr hor ver

getFrameData :: Int -> Data -> Frame
getFrameData k raw = B.take consecutive (B.drop (k * consecutive) raw)

frame :: BoundBox -> Frame -> [Light] -> String
frame bb fr ps = '#' : concatMap (color bb fr) ps

loop :: Data -> BoundBox -> [Light] -> Time -> IO ()
loop raw bb ps t = do
  fr <- return $ getFrameData t raw
  putStrLn (frame bb fr ps)
  hFlush stdout
  threadDelay (1000000 `div` fps)
  loop raw bb ps (t + 1)

main :: IO ()
main = do
  -- frames <- loadFrames
  ps <- loadPositions
  bb <- return $ boundbox ps
  frames <- B.readFile "frames.raw"
  putStrLn $ show $ bb

  hSetBuffering stdout (BlockBuffering Nothing)
  putStrLn $ "#{\"version\": 0, \"led_count\": " ++ show ledCount ++ ", \"fps\": " ++ show fps ++ "}"
  hFlush stdout
  loop frames bb ps 0
