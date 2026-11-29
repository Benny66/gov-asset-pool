<template>
  <PageShell title="资产档案">
    <div>
      <!-- 搜索栏 -->
      <el-card class="search-card" shadow="never">
        <el-form inline>
          <el-form-item label="关键字">
            <el-input
              ref="searchInputRef"
              v-model="query.keyword"
              placeholder="资产名称/编号/SN"
              clearable
              style="width: 220px"
              @keyup.enter="handleSearch"
            />
          </el-form-item>
          <el-form-item label="类别">
            <el-select v-model="query.category_code" placeholder="全部" clearable style="width: 150px">
              <el-option v-for="item in categoryOptions" :key="item.value" :label="item.label" :value="item.value" />
            </el-select>
          </el-form-item>
          <!-- 单位仅超管渲染：非超管不调 /orgs/all（内置业务角色无 orgs:view，会 403 并中断初始化） -->
          <el-form-item v-if="appStore.isAdmin" label="单位">
            <el-select
              v-model="query.org_id"
              placeholder="全部"
              clearable
              filterable
              style="width: 170px"
              @change="handleQueryOrgChange"
            >
              <el-option v-for="org in orgOptions" :key="org.id" :label="org.name" :value="org.id" />
            </el-select>
          </el-form-item>
          <!-- 地点/部门跟随「筛选单位」：超管未选单位时禁用，避免跨单位同名地点被合并成一个选项（design D10） -->
          <el-form-item label="存放地点">
            <el-select
              v-model="query.location_id"
              :disabled="!queryPlaceReady"
              :placeholder="queryPlaceReady ? '全部' : '请先选择单位'"
              clearable
              filterable
              style="width: 180px"
            >
              <el-option v-for="item in queryLocationOptions" :key="item.id" :label="item.name" :value="item.id" />
            </el-select>
          </el-form-item>
          <el-form-item label="使用部门">
            <el-select
              v-model="query.dept_id"
              :disabled="!queryPlaceReady"
              :placeholder="queryPlaceReady ? '全部' : '请先选择单位'"
              clearable
              filterable
              style="width: 180px"
            >
              <el-option v-for="item in queryDeptOptions" :key="item.id" :label="item.name" :value="item.id" />
            </el-select>
          </el-form-item>
          <el-form-item label="状态">
            <el-select v-model="query.status" placeholder="全部" clearable style="width: 130px">
              <el-option v-for="s in STATUS_OPTIONS" :key="s.value" :label="s.label" :value="s.value" />
            </el-select>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="handleSearch">查询</el-button>
            <el-button @click="handleReset">重置</el-button>
          </el-form-item>
        </el-form>
      </el-card>

      <el-card shadow="never">
        <div class="toolbar">
          <el-button v-permission="'assets:create'" type="primary" @click="openCreate">新增资产</el-button>
          <el-button v-permission="'assets:import'" @click="handleDownloadTemplate">下载导入模板</el-button>
          <el-button v-permission="'assets:import'" @click="openImport">批量导入</el-button>
          <el-button v-permission="'assets:export'" :loading="exporting" @click="handleExport">导出</el-button>
          <el-button
            v-permission="'assets:edit'"
            :disabled="!selection.length"
            @click="handleBatchIdle"
          >
            批量标记闲置
          </el-button>
          <el-button :disabled="!selection.length" @click="handleBatchPrint">批量打印二维码</el-button>
        </div>

        <el-table
          ref="tableRef"
          :data="list"
          v-loading="loading"
          border
          stripe
          row-key="id"
          @selection-change="handleSelectionChange"
        >
          <el-table-column type="selection" width="44" fixed="left" />
          <el-table-column prop="asset_no" label="资产编号" width="150" fixed="left" show-overflow-tooltip />
          <el-table-column prop="name" label="资产名称" width="180" fixed="left" show-overflow-tooltip />
          <el-table-column label="状态" width="90" fixed="left">
            <template #default="{ row }">
              <el-tag :type="statusTagType(row.status)" size="small">{{ statusLabel(row.status) }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="类别" width="110">
            <template #default="{ row }">{{ categoryLabel(row.category_code) }}</template>
          </el-table-column>
          <el-table-column prop="spec" label="规格型号" min-width="120" show-overflow-tooltip />
          <el-table-column prop="location" label="存放地点" min-width="120" show-overflow-tooltip />
          <el-table-column prop="use_dept" label="使用部门" width="120" show-overflow-tooltip />
          <el-table-column label="操作" width="300" fixed="right">
            <template #default="{ row }">
              <el-button size="small" link type="primary" @click="openDetail(row)">详情</el-button>
              <el-button
                v-if="!isArchived(row)"
                v-permission="'assets:edit'"
                size="small"
                link
                type="primary"
                @click="openEdit(row)"
              >
                编辑
              </el-button>
              <el-button size="small" link type="primary" @click="openQRCode(row)">二维码</el-button>
              <el-button
                v-if="canChangeStatus(row)"
                v-permission="'assets:edit'"
                size="small"
                link
                type="warning"
                :disabled="!canMarkIdle(row)"
                @click="handleStatus(row, 'idle')"
              >
                标记闲置
              </el-button>
              <el-button
                v-if="canChangeStatus(row)"
                v-permission="'assets:edit'"
                size="small"
                link
                type="success"
                :disabled="!canRestore(row)"
                @click="handleStatus(row, 'in_use')"
              >
                恢复使用
              </el-button>
              <el-button
                v-if="canChangeStatus(row)"
                v-permission="'assets:edit'"
                size="small"
                link
                type="danger"
                :disabled="!canScrap(row)"
                @click="handleStatus(row, 'scrapped')"
              >
                报废
              </el-button>
              <el-button
                v-if="!isArchived(row)"
                v-permission="'assets:delete'"
                size="small"
                link
                type="danger"
                @click="handleDelete(row)"
              >
                删除
              </el-button>
            </template>
          </el-table-column>
          <!-- 空状态：用下一步指引替换 Element Plus 默认「暂无数据」（design D9） -->
          <template #empty>
            <GuideEmpty
              :hint="emptyGuide.hint"
              :action-text="emptyGuide.actionText"
              :need="emptyGuide.need"
              @action="openCreate"
            />
          </template>
        </el-table>

        <el-pagination
          class="pagination"
          :current-page="query.page"
          :page-size="query.page_size"
          :total="total"
          layout="total, prev, pager, next, sizes"
          :page-sizes="[10, 20, 50]"
          @current-change="handlePageChange"
          @size-change="handleSizeChange"
        />
      </el-card>

      <!-- 新增/编辑资产 -->
      <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑资产' : '新增资产'" width="760px" top="5vh" class="asset-dialog">
        <div class="form-mode">
          <span class="mode-label">表单模式</span>
          <el-radio-group v-model="compactMode" size="small">
            <el-radio-button :value="true">精简</el-radio-button>
            <el-radio-button :value="false">完整</el-radio-button>
          </el-radio-group>
          <span class="tip">精简模式只需填写资产名称、编号、类别</span>
        </div>

        <el-alert v-if="memoryApplied && !isEdit" type="info" :closable="false" show-icon class="memory-tip">
          <span>已带出上次填写的地点/部门，可修改</span>
          <el-button link type="primary" size="small" @click="clearMemoryFields">清除</el-button>
        </el-alert>

        <el-form ref="formRef" :model="form" :rules="rules" label-width="110px">
          <el-row :gutter="12">
            <el-col :span="12">
              <el-form-item label="资产名称" prop="name">
                <el-input v-model="form.name" />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="资产编号" prop="asset_no">
                <div class="no-field">
                  <div v-if="!isEdit" class="no-mode-line">
                    <el-radio-group v-model="noMode" size="small" @change="handleNoModeChange">
                      <el-radio-button value="auto">自动生成</el-radio-button>
                      <el-radio-button value="manual">手动输入</el-radio-button>
                    </el-radio-group>
                  </div>
                  <el-input
                    v-if="!isEdit && noMode === 'auto'"
                    :model-value="noPreview"
                    disabled
                    placeholder="选择资产类别后生成预览"
                  />
                  <el-input
                    v-else
                    v-model="form.asset_no"
                    :disabled="isEdit"
                    placeholder="全局唯一，保存后不可修改"
                  />
                  <span v-if="!isEdit && noMode === 'auto'" class="no-auto-tip">保存时自动生成，编号以实际创建结果为准</span>
                </div>
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="资产类别" prop="category_code">
                <el-select v-model="form.category_code" placeholder="请选择" style="width: 100%" @change="handleCategoryChange">
                  <el-option v-for="item in categoryOptions" :key="item.value" :label="item.label" :value="item.value" />
                </el-select>
              </el-form-item>
            </el-col>

            <!-- 所属单位：仅超管可选；非超管禁用并固定本单位（design D11） -->
            <el-col :span="12">
              <el-form-item label="所属单位" prop="org_id">
                <el-select
                  v-model="form.org_id"
                  placeholder="请选择单位"
                  filterable
                  style="width: 100%"
                  :disabled="!appStore.isAdmin"
                  @change="handleOrgChange"
                >
                  <el-option
                    v-for="org in formOrgOptions"
                    :key="org.id"
                    :label="org.name"
                    :value="org.id"
                    :disabled="!!org.disabled"
                  />
                </el-select>
              </el-form-item>
            </el-col>

            <!-- 分类专属字段（随类别动态渲染，值写入 extra_attrs） -->
            <el-col v-for="field in extraFields" :key="field.key" :span="12">
              <el-form-item
                :label="fieldLabel(field)"
                :prop="field.required ? `extra_attrs.${field.key}` : undefined"
                :rules="field.required ? [{ required: true, message: `请填写${field.label}`, trigger: 'blur' }] : []"
              >
                <el-select
                  v-if="field.type === 'select'"
                  v-model="form.extra_attrs[field.key]"
                  clearable
                  placeholder="请选择"
                  style="width: 100%"
                >
                  <el-option v-for="opt in field.options || []" :key="opt" :label="opt" :value="opt" />
                </el-select>
                <el-input-number
                  v-else-if="field.type === 'number'"
                  v-model="form.extra_attrs[field.key]"
                  :controls="false"
                  style="width: 100%"
                />
                <el-input v-else v-model="form.extra_attrs[field.key]" />
              </el-form-item>
            </el-col>

            <!-- 照片：拍照/多选、压缩上传、拖拽排序，首图为主图 -->
            <el-col :span="24">
              <el-form-item label="照片">
                <div class="photo-field">
                  <div class="photo-grid">
                    <div
                      v-for="(url, index) in form.photos"
                      :key="`${url}-${index}`"
                      class="photo-item"
                      draggable="true"
                      @dragstart="handlePhotoDragStart(index)"
                      @dragover.prevent
                      @drop="handlePhotoDrop(index)"
                    >
                      <el-image
                        :src="url"
                        fit="cover"
                        class="photo-thumb"
                        :preview-src-list="form.photos"
                        :initial-index="index"
                        preview-teleported
                      />
                      <span v-if="index === 0" class="photo-main">主图</span>
                      <button type="button" class="photo-del" @click="removePhoto(index)">×</button>
                    </div>
                    <label v-if="form.photos.length < 9" class="photo-add">
                      <input
                        type="file"
                        accept="image/*"
                        capture="environment"
                        multiple
                        class="hidden-input"
                        @change="handlePhotoPick"
                      />
                      <span>{{ uploading ? '上传中…' : '+ 添加照片' }}</span>
                    </label>
                  </div>
                  <p class="tip">最多 9 张，自动压缩（长边 1600px）；拖动可排序，第 1 张为主图</p>
                </div>
              </el-form-item>
            </el-col>

            <el-col v-show="!compactMode" :span="24">
              <div class="more-title">更多信息（选填）</div>
            </el-col>
            <el-col v-show="!compactMode" :span="12">
              <el-form-item label="规格型号" prop="spec">
                <el-input v-model="form.spec" />
              </el-form-item>
            </el-col>
            <el-col v-show="!compactMode" :span="12">
              <el-form-item label="购置日期" prop="purchase_date">
                <el-date-picker v-model="form.purchase_date" type="date" value-format="YYYY-MM-DD" placeholder="选择日期" style="width: 100%" />
              </el-form-item>
            </el-col>
            <el-col v-show="!compactMode" :span="12">
              <el-form-item label="原值(元)" prop="original_value">
                <el-input-number v-model="form.original_value" :min="0" :precision="2" :step="100" style="width: 100%" />
              </el-form-item>
            </el-col>
            <!-- 存放地点/使用部门：下拉绑定主数据 ID，名称由服务端按记录名回写快照（design D2/D6） -->
            <el-col v-show="!compactMode || memoryApplied" :span="12">
              <el-form-item label="存放地点" prop="location_id">
                <el-select
                  v-model="form.location_id"
                  clearable
                  filterable
                  :loading="locationOptionsLoading"
                  :disabled="!form.org_id"
                  :placeholder="form.org_id ? '请选择存放地点' : '请先选择单位'"
                  style="width: 100%"
                >
                  <el-option
                    v-for="item in formLocationOptions"
                    :key="item.id"
                    :label="item.name"
                    :value="item.id"
                    :disabled="!!item.disabled"
                  />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col v-show="!compactMode || memoryApplied" :span="12">
              <el-form-item label="使用部门" prop="dept_id">
                <el-select
                  v-model="form.dept_id"
                  clearable
                  filterable
                  :loading="deptOptionsLoading"
                  :disabled="!form.org_id"
                  :placeholder="form.org_id ? '请选择使用部门' : '请先选择单位'"
                  style="width: 100%"
                >
                  <el-option
                    v-for="item in formDeptOptions"
                    :key="item.id"
                    :label="item.name"
                    :value="item.id"
                    :disabled="!!item.disabled"
                  />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col v-show="!compactMode" :span="12">
              <el-form-item label="SN 序列号" prop="sn">
                <el-input v-model="form.sn" />
              </el-form-item>
            </el-col>
            <el-col v-show="!compactMode" :span="12">
              <el-form-item label="标签" prop="tags">
                <el-input v-model="form.tags" placeholder="多个标签用逗号分隔" />
              </el-form-item>
            </el-col>
            <el-col v-show="!compactMode" :span="24">
              <el-form-item label="备注" prop="remark">
                <el-input v-model="form.remark" type="textarea" :rows="3" maxlength="500" show-word-limit />
              </el-form-item>
            </el-col>
          </el-row>
        </el-form>
        <template #footer>
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" :loading="submitting" @click="handleSubmit">确定</el-button>
        </template>
      </el-dialog>

      <!-- 二维码预览（新建成功后自动弹出） -->
      <el-dialog v-model="qrVisible" title="资产二维码" width="360px">
        <div class="qr-box">
          <img v-if="qrDataUrl" :src="qrDataUrl" alt="资产二维码" class="qr-img" />
          <p class="qr-no">{{ qrAsset.asset_no }}</p>
          <p class="qr-name">{{ qrAsset.name }}</p>
          <p class="qr-tip">扫码可查看资产公开信息，可打印后张贴</p>
        </div>
        <template #footer>
          <el-button @click="qrVisible = false">关闭</el-button>
          <el-button type="primary" :disabled="!qrDataUrl" @click="handlePrintQR">打印</el-button>
        </template>
      </el-dialog>

      <!-- 批量导入：先预览，确认后仅写入合法行 -->
      <el-dialog v-model="importVisible" title="批量导入资产" width="760px">
        <el-alert type="info" :closable="false" show-icon class="import-tip">
          仅支持 .xlsx；先预览校验结果，确认后合法行入库、非法行跳过。
        </el-alert>
        <div class="import-actions">
          <input ref="importInputRef" type="file" accept=".xlsx" class="hidden-input" @change="handleImportPick" />
          <el-button type="primary" :loading="previewLoading" @click="triggerImportPick">
            {{ preview ? '重新选择文件' : '选择文件并预览' }}
          </el-button>
          <el-button @click="handleDownloadTemplate">下载模板</el-button>
        </div>

        <template v-if="preview">
          <el-alert
            :type="preview.invalid_count > 0 ? 'warning' : 'success'"
            :closable="false"
            show-icon
            class="import-tip"
          >
            共 {{ preview.total || 0 }} 条，合法 {{ preview.valid_count || 0 }} 条，异常 {{ preview.invalid_count || 0 }} 条（预览不写库）
          </el-alert>
          <el-table
            :data="preview.rows || []"
            :row-class-name="importRowClass"
            border
            size="small"
            max-height="320"
          >
            <el-table-column prop="row" label="行号" width="70" />
            <el-table-column prop="name" label="资产名称" min-width="140" show-overflow-tooltip />
            <el-table-column prop="asset_no" label="资产编号" width="140" show-overflow-tooltip />
            <el-table-column prop="category_code" label="类别" width="100" />
            <el-table-column label="校验" min-width="200">
              <template #default="{ row }">
                <el-tag v-if="row.valid" type="success" size="small">通过</el-tag>
                <span v-else class="import-error">{{ importRowReason(row) }}</span>
              </template>
            </el-table-column>
          </el-table>
        </template>

        <template v-if="importResult">
          <el-alert
            :type="importResult.fail_count > 0 ? 'warning' : 'success'"
            :closable="false"
            show-icon
            class="import-tip"
          >
            导入完成：成功 {{ importResult.success_count || 0 }} 条，失败 {{ importResult.fail_count || 0 }} 条
          </el-alert>
          <el-table v-if="importErrors.length" :data="importErrors" border size="small" max-height="240">
            <el-table-column prop="row" label="行号" width="90" />
            <el-table-column prop="message" label="失败原因" />
          </el-table>
        </template>

        <template #footer>
          <el-button @click="importVisible = false">关闭</el-button>
          <el-button
            type="primary"
            :loading="importing"
            :disabled="!preview || !preview.valid_count"
            @click="handleConfirmImport"
          >
            确认导入{{ preview ? `（${preview.valid_count || 0} 条）` : '' }}
          </el-button>
        </template>
      </el-dialog>

      <!-- 批量标记闲置结果 -->
      <el-dialog v-model="batchResultVisible" title="批量标记闲置结果" width="520px">
        <el-alert type="success" :closable="false" show-icon class="import-tip">
          成功 {{ batchResult?.success_count || 0 }} 条，跳过 {{ batchResult?.skipped?.length || 0 }} 条
        </el-alert>
        <el-table v-if="batchResult?.skipped?.length" :data="batchResult.skipped" border size="small" max-height="300">
          <el-table-column label="资产" width="160">
            <template #default="{ row }">{{ row.asset_no || `#${row.id}` }}</template>
          </el-table-column>
          <el-table-column prop="reason" label="跳过原因" />
        </el-table>
        <template #footer>
          <el-button @click="batchResultVisible = false">关闭</el-button>
        </template>
      </el-dialog>

      <!-- 资产详情抽屉（完整档案 + 分类属性 + 流转历史） -->
      <el-drawer v-model="detailVisible" title="资产详情" size="640px">
        <div v-loading="detailLoading">
          <template v-if="detail">
            <el-descriptions :column="2" border size="small">
              <el-descriptions-item label="资产编号">{{ detail.asset_no }}</el-descriptions-item>
              <el-descriptions-item label="资产名称">{{ detail.name }}</el-descriptions-item>
              <el-descriptions-item label="资产类别">{{ categoryLabel(detail.category_code) }}</el-descriptions-item>
              <el-descriptions-item label="规格型号">{{ detail.spec || '-' }}</el-descriptions-item>
              <el-descriptions-item label="状态">
                <el-tag :type="statusTagType(detail.status)" size="small">{{ statusLabel(detail.status) }}</el-tag>
              </el-descriptions-item>
              <el-descriptions-item label="所属单位">{{ orgName }}</el-descriptions-item>
              <el-descriptions-item label="存放地点">{{ detail.location || '-' }}</el-descriptions-item>
              <el-descriptions-item label="使用部门">{{ detail.use_dept || '-' }}</el-descriptions-item>
              <el-descriptions-item label="购置日期">{{ detail.purchase_date || '-' }}</el-descriptions-item>
              <el-descriptions-item label="原值(元)">{{ formatMoney(detail.original_value) }}</el-descriptions-item>
              <el-descriptions-item label="SN 序列号">{{ detail.sn || '-' }}</el-descriptions-item>
              <el-descriptions-item label="标签">{{ detail.tags || '-' }}</el-descriptions-item>
              <el-descriptions-item label="来源资产编号">{{ detail.origin_asset_no || '-' }}</el-descriptions-item>
              <el-descriptions-item label="创建时间">{{ detail.created_at }}</el-descriptions-item>
              <el-descriptions-item label="备注" :span="2">{{ detail.remark || '-' }}</el-descriptions-item>
            </el-descriptions>

            <template v-if="detailExtraRows.length">
              <h4 class="section-title">分类属性</h4>
              <el-descriptions :column="2" border size="small">
                <el-descriptions-item v-for="item in detailExtraRows" :key="item.key" :label="item.label">
                  {{ item.value }}
                </el-descriptions-item>
              </el-descriptions>
            </template>

            <div v-if="detailPhotos.length" class="detail-photos">
              <el-image
                v-for="(url, index) in detailPhotos"
                :key="`${url}-${index}`"
                :src="url"
                fit="cover"
                class="photo-preview"
                :preview-src-list="detailPhotos"
                :initial-index="index"
                preview-teleported
              />
            </div>

            <h4 class="section-title">流转历史</h4>
            <el-timeline v-if="history.length">
              <el-timeline-item
                v-for="(node, idx) in history"
                :key="idx"
                :timestamp="node.operated_at"
                placement="top"
              >
                <div class="history-node">
                  <span class="history-action">{{ node.action_label || node.action }}</span>
                  <span class="history-operator">操作人：{{ node.operator_name || '-' }}</span>
                  <p v-if="node.remark" class="history-remark">{{ node.remark }}</p>
                </div>
              </el-timeline-item>
            </el-timeline>
            <el-empty v-else description="暂无流转记录" :image-size="70" />
          </template>
          <el-empty v-else-if="!detailLoading" description="资产不存在或无权查看" />
        </div>
      </el-drawer>
    </div>
  </PageShell>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import PageShell from '@/components/PageShell.vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import QRCode from 'qrcode'
import {
  getAssetList,
  getAsset,
  createAsset,
  updateAsset,
  updateAssetStatus,
  deleteAsset,
  getAssetQRCode,
  uploadAssetPhoto,
  importAssets,
  previewAssetImport,
  batchUpdateAssetStatus,
  exportAssets,
  downloadAssetImportTemplate,
  getAssetCategoryFields,
  getDictItemsByCode,
  getAllOrgs,
  getOrg,
  getPlaceOptions,
  getUserInfo,
  getNextAssetNo,
} from '@/api'
import { useAppStore } from '@/stores/app'
import { EMPTY_GUIDES } from '@/config/guides'
import GuideEmpty from '@/components/GuideEmpty.vue'
import { useFormDraft } from '@/composables/useFormDraft'
import { useHotkeys } from '@/composables/useHotkeys'

const appStore = useAppStore()

// 空状态文案取自 guides.js 单一数据源（design D9）
const emptyGuide = EMPTY_GUIDES.AssetList

const STATUS_OPTIONS = [
  { value: 'in_use', label: '在用', tag: 'success' },
  { value: 'idle', label: '闲置', tag: 'warning' },
  { value: 'transferring', label: '调剂中', tag: 'warning' },
  { value: 'transferred_out', label: '已调出', tag: 'info' },
  { value: 'scrapped', label: '已报废', tag: 'danger' },
]

// 录入记忆：按账号 + 单位隔离，仅存 localStorage（design D4）
const MEMORY_KEY = 'asset_form_memory'
const MAX_PHOTOS = 9
const PHOTO_MAX_EDGE = 1600

const list = ref([])
const total = ref(0)
const loading = ref(false)
// 单位/地点/部门按 ID 筛选（design D10）：0/空表示不筛选
const query = reactive({
  page: 1,
  page_size: 10,
  keyword: '',
  status: '',
  category_code: '',
  org_id: '',
  location_id: '',
  dept_id: '',
})
const searchInputRef = ref(null)
const tableRef = ref(null)
const selection = ref([])

// 筛选区地点/部门下拉：选项跟随筛选单位（超管未选单位时禁用）
const queryLocationOptions = ref([])
const queryDeptOptions = ref([])

// 单位候选：仅超管加载（getAllOrgs 需 orgs:view），非超管一概不请求
const orgOptions = ref([])
// 非超管本单位名称（登录态 userInfo 不含单位名，需 /auth/info 补；取不到退化为「本单位」）
const myOrgName = ref('')
// 编辑态原单位已停用时用于补名称（/orgs/all 只返回启用单位）
const orgNameCache = ref({})

// 字典：类别（后端种子 asset_category）
const categoryOptions = ref([])

// 新增/编辑
const dialogVisible = ref(false)
const isEdit = ref(false)
const submitting = ref(false)
const uploading = ref(false)
const compactMode = ref(true)
const formRef = ref(null)
const form = reactive(emptyForm())
const extraFields = ref([])
const memoryApplied = ref(false)
const draftKey = ref('asset_draft_asset_new')
const dragIndex = ref(-1)
// 资产编号模式：新增态默认自动生成（auto），可切手动输入（manual）；编辑态恒不可改
const noMode = ref('auto')
const noPreview = ref('')

// 表单里的地点/部门下拉选项（跟随 form.org_id）
const locationOptions = ref([])
const deptOptions = ref([])
const locationOptionsLoading = ref(false)
const deptOptionsLoading = ref(false)
// 编辑态已选但不在启用选项内的记录（已停用/跨单位）：追加不可选占位，保证原值可见且可清空
const disabledLocationPlaceholder = ref(null)
const disabledDeptPlaceholder = ref(null)

// 筛选单位：超管取所选单位，非超管恒为本单位
const queryScopeOrgID = computed(() => (appStore.isAdmin ? query.org_id : appStore.userInfo?.org_id || 0))
// 地点/部门下拉是否可用：没有作用单位时禁用并提示「请先选择单位」
const queryPlaceReady = computed(() => !!queryScopeOrgID.value)

// 表单单位选项：超管用启用单位（编辑态原单位已停用时补不可选占位）；非超管只有本单位
const formOrgOptions = computed(() => {
  const currentID = form.org_id
  if (!appStore.isAdmin) {
    const ownID = appStore.userInfo?.org_id
    return ownID ? [{ id: ownID, name: myOrgName.value || '本单位' }] : []
  }
  const options = orgOptions.value.map((org) => ({ id: org.id, name: org.name, disabled: false }))
  if (currentID && !options.some((org) => org.id === currentID)) {
    const name = orgNameCache.value[currentID] || `单位 #${currentID}`
    options.push({ id: currentID, name: `${name}（已停用）`, disabled: true })
  }
  return options
})

// 表单地点/部门选项：启用项 + 编辑态已选但已停用的占位（不可选，但可被清空）
const formLocationOptions = computed(() =>
  disabledLocationPlaceholder.value ? [...locationOptions.value, disabledLocationPlaceholder.value] : locationOptions.value
)
const formDeptOptions = computed(() =>
  disabledDeptPlaceholder.value ? [...deptOptions.value, disabledDeptPlaceholder.value] : deptOptions.value
)

// 提交用文本快照：跟随所选记录名（后端会以记录名为准，这里只为兼容旧接口）
function selectedPlaceName(options, id) {
  if (!id) return ''
  const hit = options.find((item) => item.id === id)
  return hit ? hit.name.replace(/（已停用）$/, '') : ''
}

const { hasDraft, restoreDraft, clearDraft, resetBaseline, refresh: refreshDraft } = useFormDraft(
  draftKey,
  form
)

// 资产编号仅「新增态 + 手动模式」必填：自动模式由后端生成编号（提交传空串），
// 编辑态编号不可改。rules 用 computed 让 el-form 随 noMode/isEdit 变化重算校验规则。
const rules = computed(() => ({
  name: [{ required: true, message: '请填写资产名称', trigger: 'blur' }],
  asset_no: !isEdit.value && noMode.value === 'manual'
    ? [{ required: true, message: '请填写资产编号', trigger: 'blur' }]
    : [],
  category_code: [{ required: true, message: '请选择资产类别', trigger: 'change' }],
}))

// 二维码
const qrVisible = ref(false)
const qrDataUrl = ref('')
const qrAsset = reactive({ asset_no: '', name: '' })

// 导入
const importVisible = ref(false)
const importInputRef = ref(null)
const importFile = ref(null)
const previewLoading = ref(false)
const preview = ref(null)
const importing = ref(false)
const importResult = ref(null)
const importErrors = computed(() => importResult.value?.errors || [])

// 批量状态
const batchResultVisible = ref(false)
const batchResult = ref(null)

// 导出
const exporting = ref(false)

// 详情抽屉
const detailVisible = ref(false)
const detailLoading = ref(false)
const detail = ref(null)
const detailFields = ref([])
const history = ref([])
const orgMap = ref({})
const orgName = computed(() => {
  const id = detail.value?.org_id
  if (!id) return '-'
  return orgMap.value[id] || `单位 #${id}`
})
const detailPhotos = computed(() => parsePhotoList(detail.value))
const detailExtraRows = computed(() => {
  const extra = parseExtraAttrs(detail.value?.extra_attrs)
  return Object.entries(extra)
    .filter(([, value]) => value !== '' && value !== null && value !== undefined)
    .map(([key, value]) => ({ key, label: extraLabel(key), value }))
})

const statusLabel = (status) => STATUS_OPTIONS.find((s) => s.value === status)?.label || status || '-'
const statusTagType = (status) => STATUS_OPTIONS.find((s) => s.value === status)?.tag || 'info'
const categoryLabel = (code) => categoryOptions.value.find((c) => c.value === code)?.label || code || '-'
const formatMoney = (v) => (v === null || v === undefined ? '-' : Number(v).toFixed(2))

// 合法手工流转：in_use ↔ idle、in_use/idle → scrapped；流程态与归档态不提供按钮
const isArchived = (row) => ['transferred_out', 'scrapped'].includes(row.status)
const canChangeStatus = (row) => ['in_use', 'idle'].includes(row.status)
const canMarkIdle = (row) => row.status === 'in_use'
const canRestore = (row) => row.status === 'idle'
const canScrap = (row) => ['in_use', 'idle'].includes(row.status)

const fieldLabel = (field) => `${field.label || field.key}${field.unit ? `（${field.unit}）` : ''}`
const extraLabel = (key) => {
  const field = detailFields.value.find((f) => f.key === key) || extraFields.value.find((f) => f.key === key)
  return field ? fieldLabel(field) : key
}

function emptyForm() {
  return {
    id: null,
    name: '',
    asset_no: '',
    category_code: '',
    org_id: null,
    spec: '',
    purchase_date: '',
    original_value: 0,
    location: '',
    use_dept: '',
    // 地点/部门引用主数据 ID（下拉 v-model 绑 ID，名称由服务端回写快照，design D2/D13）
    location_id: null,
    dept_id: null,
    sn: '',
    tags: '',
    remark: '',
    photos: [],
    extra_attrs: {},
  }
}

// 当天日期（本地时区拼接）：toISOString() 走 UTC，东八区早八点前会差一天（design D12）
function todayLocal() {
  const now = new Date()
  const pad = (n) => String(n).padStart(2, '0')
  return `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`
}

function parseExtraAttrs(raw) {
  try {
    const obj = JSON.parse(raw || '{}')
    return obj && typeof obj === 'object' && !Array.isArray(obj) ? { ...obj } : {}
  } catch (e) {
    return {}
  }
}

function parsePhotoList(row) {
  try {
    const arr = JSON.parse(row?.photos || '[]')
    if (Array.isArray(arr)) {
      const cleaned = arr.filter((url) => typeof url === 'string' && url)
      if (cleaned.length) return cleaned
    }
  } catch (e) {
    // 老数据 photos 为空/非法时回退 photo_url
  }
  return row?.photo_url ? [row.photo_url] : []
}

async function fetchList() {
  loading.value = true
  try {
    const params = { page: query.page, page_size: query.page_size, keyword: query.keyword }
    if (query.status) params.status = query.status
    if (query.category_code) params.category_code = query.category_code
    // 单位/地点/部门筛选：非超管不传 org_id（后端强制本单位），ID 为 0/空表示不筛选
    if (appStore.isAdmin && query.org_id) params.org_id = query.org_id
    if (query.location_id) params.location_id = query.location_id
    if (query.dept_id) params.dept_id = query.dept_id
    const res = await getAssetList(params)
    list.value = res.data.list || []
    total.value = res.data.total || 0
    selection.value = []
    tableRef.value?.clearSelection()
  } finally {
    loading.value = false
  }
}

async function loadDicts() {
  try {
    const res = await getDictItemsByCode('asset_category')
    categoryOptions.value = res.data || []
  } catch (e) {
    categoryOptions.value = []
  }
  // 单位候选与单位名映射：仅超管请求 /orgs/all（需 orgs:view）。
  // 非超管一律不调：内置业务角色没有该权限，请求必然 403 并弹 toast（六期踩过的坑）。
  if (!appStore.isAdmin) return
  try {
    const res = await getAllOrgs()
    const list = res.data?.list || []
    orgOptions.value = list.filter((org) => org.status === 1)
    const map = {}
    for (const org of list) map[org.id] = org.name
    orgMap.value = map
  } catch (e) {
    orgOptions.value = []
    orgMap.value = {}
  }
}

// loadMyOrgName 非超管的本单位名称：/auth/info 仅需登录，不触发 orgs:view 403
async function loadMyOrgName() {
  if (appStore.isAdmin) return
  if (!appStore.userInfo?.org_id) return
  try {
    const res = await getUserInfo({ skipGlobalError: true })
    myOrgName.value = res.data?.user?.org?.name || ''
  } catch (e) {
    myOrgName.value = ''
  }
}

// 登录态补充 org_id：登录接口返回的用户信息不含单位，记忆隔离与扫码页判定需要
async function hydrateUser() {
  if (!localStorage.getItem('token')) return
  if (appStore.userInfo?.org_id) return
  try {
    const res = await getUserInfo({ skipGlobalError: true })
    if (res.data?.user) {
      appStore.setUserInfo(res.data.user)
      appStore.setPermissions(res.data.permissions || [])
    }
  } catch (e) {
    // 静默：拿不到用户信息时退化为不启用记忆隔离
  }
}

function handleSearch() {
  query.page = 1
  fetchList()
}

function handleReset() {
  query.keyword = ''
  query.status = ''
  query.category_code = ''
  query.org_id = ''
  query.location_id = ''
  query.dept_id = ''
  // 地点/部门下拉随单位清空退回禁用态（超管需重新选单位）
  if (appStore.isAdmin) {
    queryLocationOptions.value = []
    queryDeptOptions.value = []
  } else {
    loadQueryPlaceOptions()
  }
  handleSearch()
}

// handleQueryOrgChange 切换筛选单位：清空已选地点/部门并按新单位重载选项（design D10）
function handleQueryOrgChange() {
  query.location_id = ''
  query.dept_id = ''
  loadQueryPlaceOptions()
}

// loadQueryPlaceOptions 载入筛选区地点/部门下拉（跟随筛选单位）
async function loadQueryPlaceOptions() {
  const orgID = queryScopeOrgID.value
  if (!orgID) {
    queryLocationOptions.value = []
    queryDeptOptions.value = []
    return
  }
  try {
    const [locations, departments] = await Promise.all([
      getPlaceOptions('locations', { org_id: orgID }),
      getPlaceOptions('departments', { org_id: orgID }),
    ])
    queryLocationOptions.value = locations.data || []
    queryDeptOptions.value = departments.data || []
  } catch (e) {
    // 下拉取不到不阻断列表：清空选项即可（拦截器已提示）
    queryLocationOptions.value = []
    queryDeptOptions.value = []
  }
}

function handlePageChange(page) {
  query.page = page
  fetchList()
}

function handleSizeChange(size) {
  query.page_size = size
  query.page = 1
  fetchList()
}

function handleSelectionChange(rows) {
  selection.value = rows || []
}

// loadMemory 回填上次录入的地点/部门（design D13：只存 ID，名称交由下拉选项渲染）。
// 旧结构（含 location/use_dept 文本）忽略文本、不报错，也不做名称反查——跨单位重名必然错位。
// 回填时只接受存在于当前选项内的 ID（已停用/跨单位的记录丢弃），并据此重算 memoryApplied。
function loadMemory() {
  memoryApplied.value = false
  try {
    const raw = localStorage.getItem(MEMORY_KEY)
    if (!raw) return
    const memory = JSON.parse(raw)
    if (!memory || typeof memory !== 'object') return
    const currentOrg = appStore.userInfo?.org_id || 0
    // 单位不一致时不回填（跨单位隔离）；任一侧无单位信息时按本机记忆回填
    if (memory.org_id && currentOrg && memory.org_id !== currentOrg) return
    const locationID = Number(memory.location_id) || 0
    const deptID = Number(memory.dept_id) || 0
    if (locationID && locationOptions.value.some((item) => item.id === locationID)) {
      form.location_id = locationID
    }
    if (deptID && deptOptions.value.some((item) => item.id === deptID)) {
      form.dept_id = deptID
    }
    memoryApplied.value = !!(form.location_id || form.dept_id)
  } catch (e) {
    memoryApplied.value = false
  }
}

function saveMemory() {
  try {
    localStorage.setItem(
      MEMORY_KEY,
      JSON.stringify({
        location_id: form.location_id || 0,
        dept_id: form.dept_id || 0,
        org_id: appStore.userInfo?.org_id || 0,
      })
    )
  } catch (e) {
    // 存储被禁用：忽略
  }
}

function clearMemoryFields() {
  form.location_id = null
  form.dept_id = null
  form.location = ''
  form.use_dept = ''
  memoryApplied.value = false
  try {
    localStorage.removeItem(MEMORY_KEY)
  } catch (e) {
    // 忽略
  }
}

// handleOrgChange 单位变化：清空已选地点/部门（跨单位 ID 无意义）并按新单位重载选项（design D10）
function handleOrgChange() {
  form.location_id = null
  form.dept_id = null
  form.location = ''
  form.use_dept = ''
  disabledLocationPlaceholder.value = null
  disabledDeptPlaceholder.value = null
  memoryApplied.value = false
  loadFormPlaceOptions()
}

// loadFormPlaceOptions 载入表单地点/部门下拉，范围由 form.org_id 决定
async function loadFormPlaceOptions() {
  const orgID = form.org_id
  if (!orgID) {
    locationOptions.value = []
    deptOptions.value = []
    return
  }
  locationOptionsLoading.value = true
  deptOptionsLoading.value = true
  try {
    const [locations, departments] = await Promise.all([
      getPlaceOptions('locations', { org_id: orgID }),
      getPlaceOptions('departments', { org_id: orgID }),
    ])
    if (orgID !== form.org_id) return // 快速切换单位时丢弃过期响应
    locationOptions.value = locations.data || []
    deptOptions.value = departments.data || []
  } catch (e) {
    if (orgID !== form.org_id) return
    locationOptions.value = []
    deptOptions.value = []
  } finally {
    locationOptionsLoading.value = false
    deptOptionsLoading.value = false
  }
}

// placeholderOf 编辑态已选但不在启用选项内（已停用/跨单位）时追加的不可选占位，
// 名称取资产上的快照文本，保证原值可见、不可再选、可被清空（design D10）
function placeholderOf(id, name, options) {
  if (!id || options.some((item) => item.id === id)) return null
  return { id, name: `${name || '已停用记录'}（已停用）`, disabled: true }
}

async function openCreate() {
  isEdit.value = false
  compactMode.value = true
  Object.assign(form, emptyForm())
  // 单位默认：超管优先沿用当前筛选单位，否则本单位；非超管恒本单位（选择器禁用）
  form.org_id = appStore.isAdmin
    ? query.org_id || appStore.userInfo?.org_id || null
    : appStore.userInfo?.org_id || null
  // 购置日期默认当天（design D12）：草稿恢复在其后，草稿里有值时以草稿为准
  form.purchase_date = todayLocal()
  extraFields.value = []
  dragIndex.value = -1
  noMode.value = 'auto'
  noPreview.value = ''
  disabledLocationPlaceholder.value = null
  disabledDeptPlaceholder.value = null
  await loadFormPlaceOptions()
  loadMemory()
  draftKey.value = 'asset_draft_asset_new'
  dialogVisible.value = true
  formRef.value?.clearValidate()
  maybeRestoreDraft()
  refreshNoPreview()
}

async function openEdit(row) {
  isEdit.value = true
  compactMode.value = false
  Object.assign(form, emptyForm(), {
    id: row.id,
    name: row.name,
    asset_no: row.asset_no,
    category_code: row.category_code,
    org_id: row.org_id || appStore.userInfo?.org_id || null,
    spec: row.spec,
    purchase_date: row.purchase_date,
    original_value: row.original_value || 0,
    location: row.location,
    use_dept: row.use_dept,
    location_id: row.location_id || null,
    dept_id: row.dept_id || null,
    sn: row.sn,
    tags: row.tags,
    remark: row.remark,
    photos: parsePhotoList(row),
    extra_attrs: parseExtraAttrs(row.extra_attrs),
  })
  memoryApplied.value = false
  dragIndex.value = -1
  noMode.value = 'auto'
  noPreview.value = ''
  // 原单位已停用时 /orgs/all 取不到名称，补一次详情给「（已停用）」占位用
  if (appStore.isAdmin && form.org_id && !orgOptions.value.some((org) => org.id === form.org_id)) {
    try {
      const res = await getOrg(form.org_id, { skipGlobalError: true })
      if (res.data?.name) orgNameCache.value = { ...orgNameCache.value, [form.org_id]: res.data.name }
    } catch (e) {
      // 取不到名称时占位文案退化为「单位 #id（已停用）」
    }
  }
  await loadFormPlaceOptions()
  // 已选记录若已停用/跨单位，追加不可选占位（design D10）
  disabledLocationPlaceholder.value = placeholderOf(form.location_id, row.location, locationOptions.value)
  disabledDeptPlaceholder.value = placeholderOf(form.dept_id, row.use_dept, deptOptions.value)
  draftKey.value = `asset_draft_asset_${row.id}`
  dialogVisible.value = true
  formRef.value?.clearValidate()
  if (row.category_code) loadCategoryFields(row.category_code)
  maybeRestoreDraft()
}

function maybeRestoreDraft() {
  refreshDraft()
  resetBaseline()
  if (!hasDraft.value) return
  ElMessageBox.confirm('检测到未提交的草稿，是否恢复？', '发现草稿', {
    type: 'info',
    confirmButtonText: '恢复草稿',
    cancelButtonText: '清除草稿',
  })
    .then(() => {
      restoreDraft()
      if (form.category_code) loadCategoryFields(form.category_code)
      // 草稿可能带出类别，新增态自动模式据此刷新编号预览
      refreshNoPreview()
    })
    .catch(() => {
      clearDraft()
    })
}

function handleCategoryChange() {
  loadCategoryFields(form.category_code)
  // 类别变化（新增态自动模式）重新拉取预览编号
  refreshNoPreview()
}

// 自动模式按类别拉取只读预览编号；失败仅清空预览、不报错、不阻断填写。
// 用 seq 防止快速切换类别时旧响应覆盖新值。
let noPreviewSeq = 0
async function refreshNoPreview() {
  if (isEdit.value || noMode.value !== 'auto' || !form.category_code) {
    noPreview.value = ''
    return
  }
  const seq = ++noPreviewSeq
  try {
    const res = await getNextAssetNo({ category_code: form.category_code })
    if (seq !== noPreviewSeq) return
    noPreview.value = res.data?.asset_no || ''
  } catch (e) {
    if (seq !== noPreviewSeq) return
    noPreview.value = ''
  }
}

// 切换编号模式时清理残留，避免把自动预览值或草稿里的旧编号带进另一种模式：
// 统一清空手填值与预览；切回自动时再按当前类别重新拉取预览。
function handleNoModeChange() {
  form.asset_no = ''
  noPreview.value = ''
  formRef.value?.clearValidate(['asset_no'])
  if (noMode.value === 'auto') refreshNoPreview()
}

let fieldRequestSeq = 0
async function loadCategoryFields(categoryCode) {
  // 切换类别时清除不属于新类别的专属字段值（design D2）
  if (!categoryCode) {
    extraFields.value = []
    form.extra_attrs = {}
    return
  }
  const seq = ++fieldRequestSeq
  let fields = []
  try {
    const res = await getAssetCategoryFields({ category_code: categoryCode })
    fields = res.data?.fields || []
  } catch (e) {
    // 模板缺失/接口不可用：降级为仅通用字段，不阻断保存
    fields = []
  }
  if (seq !== fieldRequestSeq) return
  extraFields.value = Array.isArray(fields) ? fields : []
  pruneExtraAttrs()
}

function pruneExtraAttrs() {
  const allowed = new Set(extraFields.value.map((field) => field.key))
  if (!form.extra_attrs || typeof form.extra_attrs !== 'object') {
    form.extra_attrs = {}
    return
  }
  Object.keys(form.extra_attrs).forEach((key) => {
    if (!allowed.has(key)) delete form.extra_attrs[key]
  })
}

// 照片压缩：长边 >1600 等比缩放，JPEG 0.8；失败回退原文件
function compressImage(file) {
  return new Promise((resolve) => {
    if (!file.type || !file.type.startsWith('image/')) {
      resolve(file)
      return
    }
    const objectUrl = URL.createObjectURL(file)
    const image = new Image()
    image.onload = () => {
      const scale = Math.min(1, PHOTO_MAX_EDGE / Math.max(image.width, image.height))
      const width = Math.max(1, Math.round(image.width * scale))
      const height = Math.max(1, Math.round(image.height * scale))
      const canvas = document.createElement('canvas')
      canvas.width = width
      canvas.height = height
      const ctx = canvas.getContext('2d')
      ctx.drawImage(image, 0, 0, width, height)
      URL.revokeObjectURL(objectUrl)
      canvas.toBlob((blob) => resolve(blob || file), 'image/jpeg', 0.8)
    }
    image.onerror = () => {
      URL.revokeObjectURL(objectUrl)
      resolve(file)
    }
    image.src = objectUrl
  })
}

async function handlePhotoPick(event) {
  const files = Array.from(event.target.files || [])
  event.target.value = ''
  if (!files.length) return
  const remaining = MAX_PHOTOS - form.photos.length
  if (remaining <= 0) {
    ElMessage.warning(`最多上传 ${MAX_PHOTOS} 张照片`)
    return
  }
  if (files.length > remaining) {
    ElMessage.warning(`最多 ${MAX_PHOTOS} 张，本次仅保留前 ${remaining} 张`)
  }
  uploading.value = true
  try {
    for (const file of files.slice(0, remaining)) {
      if (!file.type || !file.type.startsWith('image/')) {
        ElMessage.warning(`「${file.name}」不是图片，已跳过`)
        continue
      }
      const blob = await compressImage(file)
      const formData = new FormData()
      formData.append('file', blob, 'photo.jpg')
      const res = await uploadAssetPhoto(formData)
      const url = res.data?.url
      if (url) form.photos.push(url)
    }
  } catch (e) {
    // 上传失败由拦截器 toast，已成功的图片保留
  } finally {
    uploading.value = false
  }
}

function handlePhotoDragStart(index) {
  dragIndex.value = index
}

function handlePhotoDrop(index) {
  const from = dragIndex.value
  dragIndex.value = -1
  if (from < 0 || from === index) return
  const [moved] = form.photos.splice(from, 1)
  if (!moved) return
  form.photos.splice(index, 0, moved)
}

function removePhoto(index) {
  form.photos.splice(index, 1)
}

function buildExtraPayload() {
  const result = {}
  Object.entries(form.extra_attrs || {}).forEach(([key, value]) => {
    if (value === '' || value === null || value === undefined) return
    result[key] = value
  })
  return result
}

async function handleSubmit() {
  if (submitting.value || !dialogVisible.value) return
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return

  const payload = {
    name: form.name,
    category_code: form.category_code,
    // 所属单位：超管取所选单位，非超管取登录账号单位（后端对非超管忽略该字段）
    org_id: appStore.isAdmin ? form.org_id || null : appStore.userInfo?.org_id || null,
    spec: form.spec,
    purchase_date: form.purchase_date || '',
    original_value: Number(form.original_value) || 0,
    // 清空时显式传 null（不是 undefined）：后端用 json.RawMessage 区分「未传」与「清空」（design D6）
    location_id: form.location_id ?? null,
    dept_id: form.dept_id ?? null,
    // 保留文本字段供旧接口兼容，取值跟随所选记录名
    location: selectedPlaceName(formLocationOptions.value, form.location_id),
    use_dept: selectedPlaceName(formDeptOptions.value, form.dept_id),
    sn: form.sn,
    tags: form.tags,
    remark: form.remark,
    photo_url: form.photos[0] || '',
    // 后端 CreateAsset/UpdateAsset 的 photos/extra_attrs 是 json.RawMessage（契约：可传数组/对象），
    // 传 JSON.stringify 出来的字符串会被当成 JSON 字符串字面量，"[]" 反序列化失败报「图片列表格式不正确」
    photos: form.photos || [],
    extra_attrs: buildExtraPayload(),
  }

  submitting.value = true
  try {
    let created = null
    if (isEdit.value) {
      await updateAsset(form.id, payload)
      ElMessage.success('更新成功')
    } else {
      // 自动模式提交空编号交由后端按规则生成（预览值只是只读估算、可能被占用，绝不能提交）；
      // 手动模式提交用户输入值。成功后一律以响应里的最终编号为准。
      const assetNo = noMode.value === 'auto' ? '' : form.asset_no
      const res = await createAsset({ ...payload, asset_no: assetNo })
      created = res.data
      ElMessage.success('创建成功')
      saveMemory()
    }
    clearDraft()
    dialogVisible.value = false
    fetchList()
    // 新建成功后立即弹出二维码预览（asset-qrcode spec），编号取后端响应 data.asset_no
    if (created?.id) {
      openQRCode({
        id: created.id,
        asset_no: created.asset_no || form.asset_no,
        name: created.name || form.name,
      })
    }
  } catch (e) {
    // 编号重复等业务错误由拦截器统一 toast，保持弹窗可继续修改
  } finally {
    submitting.value = false
  }
}

function handleStatus(row, status) {
  const action = status === 'idle' ? '标记闲置' : status === 'in_use' ? '恢复使用' : '报废'
  ElMessageBox.confirm(`确定将「${row.name}」${action}？`, '提示', {
    type: status === 'scrapped' ? 'warning' : 'info',
    confirmButtonText: action,
    cancelButtonText: '取消',
  })
    .then(async () => {
      await updateAssetStatus(row.id, { status })
      ElMessage.success(`${action}成功`)
      fetchList()
    })
    .catch(() => {})
}

function handleDelete(row) {
  ElMessageBox.confirm(`确定删除资产「${row.name}（${row.asset_no}）」？删除后不可恢复。`, '警告', {
    type: 'error',
    confirmButtonText: '删除',
    cancelButtonText: '取消',
  })
    .then(async () => {
      await deleteAsset(row.id)
      ElMessage.success('删除成功')
      fetchList()
    })
    .catch(() => {})
}

async function handleBatchIdle() {
  if (!selection.value.length) return
  const count = selection.value.length
  try {
    await ElMessageBox.confirm(`确定将选中的 ${count} 条资产标记为闲置？`, '批量标记闲置', {
      type: 'warning',
      confirmButtonText: '标记闲置',
      cancelButtonText: '取消',
    })
  } catch (e) {
    return
  }
  try {
    const res = await batchUpdateAssetStatus({
      ids: selection.value.map((row) => row.id),
      status: 'idle',
    })
    batchResult.value = res.data || { success_count: 0, skipped: [] }
    batchResultVisible.value = true
    ElMessage.success(`成功 ${batchResult.value.success_count || 0} 条`)
    fetchList()
  } catch (e) {
    // 权限/参数错误由拦截器 toast
  }
}

async function openQRCode(row) {
  qrAsset.asset_no = row.asset_no
  qrAsset.name = row.name
  qrDataUrl.value = ''
  qrVisible.value = true
  try {
    const res = await getAssetQRCode(row.id)
    const content = res.data?.qr_content || ''
    if (!content) {
      ElMessage.warning('未获取到二维码内容')
      return
    }
    // 前端本地生成：内网/离线环境同样可渲染，不依赖外部二维码服务
    qrDataUrl.value = await QRCode.toDataURL(content, { width: 320, margin: 1 })
  } catch (e) {
    qrVisible.value = false
  }
}

// 打印二维码：另开窗口只放二维码与资产编号，避免整页布局与弹窗样式干扰
function handlePrintQR() {
  const win = window.open('', '_blank', 'width=480,height=680')
  if (!win) {
    ElMessage.warning('打印窗口被浏览器拦截，请允许本站弹出窗口')
    return
  }
  const doc = win.document
  doc.title = `资产二维码 ${qrAsset.asset_no}`
  const style = doc.createElement('style')
  style.textContent =
    'body{margin:0;padding:24px;font-family:sans-serif;text-align:center}' +
    'img{width:300px;height:300px;display:block;margin:0 auto}' +
    '.no{font-size:18px;font-weight:600;margin:12px 0 4px}' +
    '.name{font-size:14px;color:#666;margin:0}'
  doc.head.appendChild(style)
  const img = doc.createElement('img')
  img.src = qrDataUrl.value
  img.alt = '资产二维码'
  const no = doc.createElement('div')
  no.className = 'no'
  no.textContent = qrAsset.asset_no
  const name = doc.createElement('div')
  name.className = 'name'
  name.textContent = qrAsset.name
  doc.body.appendChild(img)
  doc.body.appendChild(no)
  doc.body.appendChild(name)
  doc.close()
  win.focus()
  win.print()
}

// A4 多码：3 列 × 4 行/页，超过 12 个自动续页（浏览器打印 CSS）
async function handleBatchPrint() {
  if (!selection.value.length) return
  const rows = selection.value.filter((row) => row.qr_token)
  if (!rows.length) {
    ElMessage.warning('所选资产缺少二维码标识，无法批量打印')
    return
  }
  if (rows.length !== selection.value.length) {
    ElMessage.warning(`${selection.value.length - rows.length} 条资产缺少二维码标识，已跳过`)
  }
  const origin = window.location.origin
  try {
    const items = []
    for (const row of rows) {
      items.push({
        assetNo: row.asset_no,
        name: row.name,
        dataUrl: await QRCode.toDataURL(`${origin}/public/asset/${row.qr_token}`, { width: 240, margin: 1 }),
      })
    }
    printA4QRCodes(items)
  } catch (e) {
    ElMessage.error('生成二维码失败，请稍后重试')
  }
}

function printA4QRCodes(items) {
  const win = window.open('', '_blank', 'width=900,height=1200')
  if (!win) {
    ElMessage.warning('打印窗口被浏览器拦截，请允许本站弹出窗口')
    return
  }
  const doc = win.document
  doc.title = '资产二维码批量打印'
  const style = doc.createElement('style')
  style.textContent = [
    '@page { size: A4; margin: 10mm; }',
    'body { margin:0; font-family: sans-serif; }',
    '.sheet { display:grid; grid-template-columns: repeat(3, 1fr); gap: 6mm; page-break-after: always; }',
    '.sheet:last-child { page-break-after: auto; }',
    '.cell { text-align:center; page-break-inside: avoid; }',
    '.cell img { width:44mm; height:44mm; display:block; margin:0 auto; }',
    '.no { font-size:10pt; font-weight:600; margin-top:2mm; }',
    '.name { font-size:9pt; color:#444; }',
  ].join('')
  doc.head.appendChild(style)
  for (let i = 0; i < items.length; i += 12) {
    const sheet = doc.createElement('div')
    sheet.className = 'sheet'
    items.slice(i, i + 12).forEach((item) => {
      const cell = doc.createElement('div')
      cell.className = 'cell'
      const img = doc.createElement('img')
      img.src = item.dataUrl
      img.alt = '资产二维码'
      const no = doc.createElement('div')
      no.className = 'no'
      no.textContent = item.assetNo || ''
      const name = doc.createElement('div')
      name.className = 'name'
      name.textContent = item.name || ''
      cell.appendChild(img)
      cell.appendChild(no)
      cell.appendChild(name)
      sheet.appendChild(cell)
    })
    doc.body.appendChild(sheet)
  }
  doc.close()
  win.focus()
  win.print()
}

function openImport() {
  importResult.value = null
  preview.value = null
  importFile.value = null
  importVisible.value = true
}

function triggerImportPick() {
  importInputRef.value?.click()
}

async function handleImportPick(event) {
  const file = event.target.files?.[0]
  event.target.value = ''
  if (!file) return
  if (!file.name.toLowerCase().endsWith('.xlsx')) {
    ElMessage.warning('仅支持 .xlsx 格式文件')
    return
  }
  importFile.value = file
  importResult.value = null
  preview.value = null
  previewLoading.value = true
  try {
    const formData = new FormData()
    formData.append('file', file)
    const res = await previewAssetImport(formData)
    preview.value = res.data || { total: 0, valid_count: 0, invalid_count: 0, rows: [] }
  } catch (e) {
    // 文件类型/表头错误由拦截器 toast
  } finally {
    previewLoading.value = false
  }
}

function importRowClass({ row }) {
  return row.valid ? '' : 'import-row-invalid'
}

function importRowReason(row) {
  if (Array.isArray(row.errors) && row.errors.length) return row.errors.join('；')
  return row.reason || '校验不通过'
}

async function handleConfirmImport() {
  if (!importFile.value || importing.value) return
  importing.value = true
  try {
    const formData = new FormData()
    formData.append('file', importFile.value)
    const res = await importAssets(formData)
    importResult.value = res.data || { success_count: 0, fail_count: 0, errors: [] }
    preview.value = null
    if ((importResult.value.success_count || 0) > 0) fetchList()
  } catch (e) {
    // 失败原因由拦截器 toast
  } finally {
    importing.value = false
  }
}

// 下载 blob 文件（沿用基座字典页的下载方式）
function downloadBlob(res, fallbackName) {
  const blob = new Blob([res.data], {
    type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
  })
  let filename = fallbackName
  const cd = res.headers && res.headers['content-disposition']
  if (cd) {
    const m = /filename\*=UTF-8''([^;]+)/.exec(cd)
    if (m && m[1]) {
      try {
        filename = decodeURIComponent(m[1])
      } catch (e) {
        // 保留兜底文件名
      }
    }
  }
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  URL.revokeObjectURL(url)
}

async function handleDownloadTemplate() {
  const res = await downloadAssetImportTemplate()
  downloadBlob(res, '资产导入模板.xlsx')
}

async function handleExport() {
  exporting.value = true
  try {
    const params = { keyword: query.keyword }
    if (query.status) params.status = query.status
    if (query.category_code) params.category_code = query.category_code
    // 导出即当前筛选视图：单位/地点/部门与列表同源（design D10）
    if (appStore.isAdmin && query.org_id) params.org_id = query.org_id
    if (query.location_id) params.location_id = query.location_id
    if (query.dept_id) params.dept_id = query.dept_id
    const res = await exportAssets(params)
    downloadBlob(res, '资产台账.xlsx')
  } finally {
    exporting.value = false
  }
}

async function openDetail(row) {
  detailVisible.value = true
  detailLoading.value = true
  detail.value = null
  detailFields.value = []
  history.value = []
  try {
    const res = await getAsset(row.id)
    detail.value = res.data
    // GET /assets/:id 已返回与档案同级的 history（action_label 中文、时间正序）
    history.value = res.data?.history || []
    if (res.data?.category_code) loadDetailFields(res.data.category_code)
  } finally {
    detailLoading.value = false
  }
}

async function loadDetailFields(categoryCode) {
  try {
    const res = await getAssetCategoryFields({ category_code: categoryCode })
    detailFields.value = res.data?.fields || []
  } catch (e) {
    detailFields.value = []
  }
}

// Esc 关闭最上层弹层；Ctrl/Cmd+S 仅在表单弹窗打开时保存
function closeTopLayer() {
  if (qrVisible.value) {
    qrVisible.value = false
    return true
  }
  if (batchResultVisible.value) {
    batchResultVisible.value = false
    return true
  }
  if (importVisible.value) {
    importVisible.value = false
    return true
  }
  if (detailVisible.value) {
    detailVisible.value = false
    return true
  }
  if (dialogVisible.value) {
    dialogVisible.value = false
    return true
  }
  return false
}

useHotkeys({
  save: () => {
    if (!dialogVisible.value) return false
    handleSubmit()
    return true
  },
  search: () => {
    // 弹层打开时把焦点留给弹层，不抢占到背景搜索框
    if (dialogVisible.value || importVisible.value || detailVisible.value) return false
    searchInputRef.value?.focus()
    return true
  },
  escape: closeTopLayer,
})

onMounted(async () => {
  loadDicts()
  fetchList()
  await hydrateUser()
  // 非超管本单位名称（表单单位只读展示）与筛选区地点/部门下拉
  loadMyOrgName()
  loadQueryPlaceOptions()
})
</script>

<style scoped>
.search-card {
  margin-bottom: 16px;
}
.toolbar {
  margin-bottom: 16px;
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.pagination {
  margin-top: 16px;
  justify-content: flex-end;
}
.form-mode {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;
}
.no-field {
  width: 100%;
}
.no-mode-line {
  margin-bottom: 8px;
}
.no-auto-tip {
  display: block;
  margin-top: 4px;
  font-size: 12px;
  color: #909399;
}
.mode-label {
  font-size: 13px;
  color: #606266;
}
.memory-tip {
  margin-bottom: 12px;
}
.more-title {
  margin: 4px 0 12px;
  font-size: 13px;
  font-weight: 600;
  color: #303133;
}
.photo-field {
  width: 100%;
}
.photo-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}
.photo-item {
  position: relative;
  width: 88px;
  height: 88px;
  cursor: move;
}
.photo-thumb {
  width: 88px;
  height: 88px;
  border-radius: 6px;
  border: 1px solid #ebeef5;
}
.photo-main {
  position: absolute;
  left: 0;
  bottom: 0;
  padding: 1px 6px;
  font-size: 11px;
  color: #fff;
  background: rgba(64, 158, 255, 0.9);
  border-radius: 0 6px 0 6px;
}
.photo-del {
  position: absolute;
  top: -6px;
  right: -6px;
  width: 18px;
  height: 18px;
  padding: 0;
  font-size: 14px;
  line-height: 16px;
  color: #fff;
  cursor: pointer;
  background: #f56c6c;
  border: none;
  border-radius: 50%;
}
.photo-add {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 88px;
  height: 88px;
  font-size: 12px;
  color: #909399;
  cursor: pointer;
  border: 1px dashed #c0c4cc;
  border-radius: 6px;
}
.photo-add:hover {
  color: #409eff;
  border-color: #409eff;
}
.hidden-input {
  display: none;
}
.tip {
  margin: 8px 0 0;
  font-size: 12px;
  color: #909399;
}
.qr-box {
  text-align: center;
}
.qr-img {
  width: 220px;
  height: 220px;
}
.qr-no {
  margin: 10px 0 2px;
  font-weight: 600;
}
.qr-name {
  margin: 0;
  font-size: 13px;
  color: #606266;
}
.qr-tip {
  margin-top: 10px;
  font-size: 12px;
  color: #909399;
}
.import-tip {
  margin-bottom: 12px;
}
.import-actions {
  display: flex;
  gap: 12px;
  margin-bottom: 12px;
}
.import-error {
  color: #f56c6c;
  font-size: 12px;
}
:deep(.import-row-invalid) {
  --el-table-tr-bg-color: #fef0f0;
}
.section-title {
  margin: 20px 0 12px;
  font-size: 14px;
  color: #303133;
}
.detail-photos {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 12px;
}
.photo-preview {
  width: 88px;
  height: 88px;
  border-radius: 6px;
  border: 1px solid #ebeef5;
}
.history-action {
  font-weight: 600;
  margin-right: 8px;
}
.history-operator {
  font-size: 12px;
  color: #909399;
}
.history-remark {
  margin: 4px 0 0;
  font-size: 13px;
  color: #606266;
}
:global(.asset-dialog .el-dialog__body) {
  max-height: 68vh;
  overflow: auto;
}
</style>
