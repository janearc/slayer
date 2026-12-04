//go:build nanovdb && cgo

#include "nvdb.h"

#include <cmath>
#include <cstdlib>
#include <cstring>
#include <limits>
#include <sstream>

#include <nanovdb/io/IO.h>
#include <nanovdb/math/SampleFromVoxels.h>
#include <nanovdb/tools/CreateNanoGrid.h>
#include <nanovdb/tools/GridValidator.h>

using Handle = nanovdb::GridHandle<nanovdb::HostBuffer>;

extern "C" void *slayer_nvdb_open(const void *data, size_t size, double bounds[7]) {
    try {
        using namespace nanovdb;
        if (size < sizeof(io::FileHeader) + sizeof(io::FileMetaData)) return nullptr;
        io::FileHeader file;
        io::FileMetaData meta;
        const auto *bytes = static_cast<const char *>(data);
        std::memcpy(&file, bytes, sizeof(file));
        std::memcpy(&meta, bytes + sizeof(file), sizeof(meta));
        if (!file.isValid() || !file.version.isCompatible() || file.gridCount != 1 ||
            file.codec != io::Codec::NONE || meta.codec != io::Codec::NONE || meta.gridSize != meta.fileSize ||
            meta.gridType != GridType::Float || meta.gridClass != GridClass::LevelSet ||
            meta.nameSize == 0 || meta.nameSize > 256 || meta.blindDataCount != 0) return nullptr;
        const auto offset = sizeof(file) + sizeof(meta) + meta.nameSize;
        if (offset >= size || bytes[offset-1] != '\0' || meta.gridSize != size-offset ||
            meta.gridSize < sizeof(GridData) + sizeof(TreeData)) return nullptr;
        GridData head;
        TreeData tree;
        std::memcpy(&head, bytes+offset, sizeof(head));
        std::memcpy(&tree, bytes+offset+sizeof(head), sizeof(tree));
        if (!head.isValid() || head.mGridSize != meta.gridSize || head.mGridCount != 1 ||
            head.mGridIndex != 0 || head.mGridType != GridType::Float ||
            head.mGridClass != GridClass::LevelSet || head.mBlindMetadataCount != 0 ||
            !head.mFlags.isMaskOn(GridFlags::IsBreadthFirst)) return nullptr;
        using Grid = NanoGrid<float>;
        const size_t nodeSize[] = {
            sizeof(Grid::TreeType::LeafNodeType), sizeof(Grid::TreeType::Node1),
            sizeof(Grid::TreeType::Node2)
        };
        const size_t treeSize = meta.gridSize - sizeof(GridData);
        using RootData = Grid::TreeType::RootType::DataType;
        const int64_t rootOffset = tree.mNodeOffset[3];
        if (rootOffset < int64_t(sizeof(TreeData)) || rootOffset%NANOVDB_DATA_ALIGNMENT ||
            uint64_t(rootOffset) > treeSize || sizeof(RootData) > treeSize-rootOffset) return nullptr;
        uint32_t tiles;
        std::memcpy(&tiles, bytes+offset+sizeof(GridData)+rootOffset+offsetof(RootData, mTableSize), sizeof(tiles));
        int64_t next = treeSize;
        for (int level=0; level<3; level++) {
            const auto count = tree.mNodeCount[level];
            const auto at = tree.mNodeOffset[level];
            if (count == 0 || at <= rootOffset || at%NANOVDB_DATA_ALIGNMENT ||
                at >= next || count > uint64_t(next-at)/nodeSize[level]) return nullptr;
            next = at;
        }
        if (sizeof(RootData) > uint64_t(next-rootOffset) || tiles >
            (next-rootOffset-sizeof(RootData))/sizeof(RootData::Tile)) return nullptr;
        auto buffer = HostBuffer::create(meta.gridSize);
        std::memcpy(buffer.data(), bytes + offset, meta.gridSize);
        auto handle = std::make_unique<Handle>(std::move(buffer));
        const auto *grid = handle->grid<float>();
        if (!grid || !tools::isValid(grid, CheckMode::Full)) return nullptr;
        const auto pitch = grid->voxelSize();
        if (!(pitch[0] > 0) || !std::isfinite(pitch[0]) ||
            std::abs(pitch[1]-pitch[0]) > pitch[0]*1e-8 ||
            std::abs(pitch[2]-pitch[0]) > pitch[0]*1e-8) return nullptr;
        const auto &box = grid->worldBBox();
        for (int axis=0; axis<3; axis++) {
            bounds[axis] = box.min()[axis];
            bounds[axis+3] = box.max()[axis];
        }
        bounds[6] = pitch[0];
        return handle.release();
    } catch (...) {
        return nullptr;
    }
}

extern "C" void slayer_nvdb_close(void *handle) {
    delete static_cast<Handle *>(handle);
}

extern "C" double slayer_nvdb_sample(void *handle, double x, double y, double z) {
    const auto *grid = static_cast<Handle *>(handle)->grid<float>();
    auto accessor = grid->getAccessor();
    auto sampler = nanovdb::math::createSampler<1>(accessor);
    const auto ijk = grid->worldToIndex(nanovdb::Vec3d(x,y,z));
    constexpr double limit = std::numeric_limits<int32_t>::max()-2;
    for (int axis=0; axis<3; axis++) {
        if (!(std::abs(ijk[axis]) <= limit)) return grid->tree().background();
    }
    return sampler(ijk);
}

extern "C" void *slayer_nvdb_encode(const char *name, double pitch, const double origin[3],
    const int dims[3], const float *samples, size_t *size) {
    try {
        using namespace nanovdb;
        using Grid = tools::build::Grid<float>;
        const float band = static_cast<float>(pitch*3);
        Grid field(band, name, GridClass::LevelSet);
        field.setTransform(pitch, Vec3d(origin[0],origin[1],origin[2]));
        auto access = field.getAccessor();
        size_t index = 0;
        bool inside = false;
        for (int z=0; z<dims[2]; z++) {
            for (int y=0; y<dims[1]; y++) {
                for (int x=0; x<dims[0]; x++) {
                    const float value = samples[index++];
                    if (std::abs(value) < band) {
                        access.setValue(Coord(x,y,z), value);
                        inside |= value < 0;
                    }
                }
            }
        }
        if (!inside) return nullptr;
        tools::build::NodeManager<Grid> manager(field);
        tools::build::sdfToLevelSet(manager);
        tools::CreateNanoGrid<Grid> convert(field);
        auto handle = convert.getHandle<float>();
        std::ostringstream stream(std::ios::binary);
        io::writeGrid(stream, handle, io::Codec::NONE);
        const auto encoded = stream.str();
        void *result = std::malloc(encoded.size());
        if (!result) return nullptr;
        std::memcpy(result, encoded.data(), encoded.size());
        *size = encoded.size();
        return result;
    } catch (...) {
        return nullptr;
    }
}
