// handwritten_impl.go — ch009 B1 方向二实验件：手写实现层对接生成接口。
// 签名由 gen_api.go ServerInterface 机械提取（与 baseline internal/impl/api 同款工艺）。
// 仅 ContractsCreateContract 消费生成模型可选字段 ProjectLocation（*string）。
package implapi

import (
	"encoding/json"
	"fmt"
	"net/http"

	genapi "drift-lab/internal/gen/api"
)

// Server 手写实现壳。
type Server struct{}

// 编译期保证：签名漂移在 build 门即红。
var _ genapi.ServerInterface = (*Server)(nil)

func notYet(w http.ResponseWriter) { http.Error(w, "not implemented", http.StatusNotImplemented) }

func (s *Server) FrontendBindMetaGetFrontendBindSnapshot(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) AuthLogin(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) AuthLogout(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) AuthGetCurrentUser(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) AuthGetMenus(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) AuthNativeLogin(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) AuthGetPermissions(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) AuthRefresh(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) AuthSsoAuthorize(w http.ResponseWriter, r *http.Request, params genapi.AuthSsoAuthorizeParams) { notYet(w) }

func (s *Server) AuthSsoCallback(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) AuthSwitchTenant(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) CalculationMethodsListCalculationMethods(w http.ResponseWriter, r *http.Request, params genapi.CalculationMethodsListCalculationMethodsParams) { notYet(w) }

func (s *Server) CalculationMethodsCreateCalculationMethod(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) CalculationMethodsDeleteCalculationMethod(w http.ResponseWriter, r *http.Request, inspectionObjectCode string, inspectionParameterCode string) { notYet(w) }

func (s *Server) CalculationMethodsGetCalculationMethod(w http.ResponseWriter, r *http.Request, inspectionObjectCode string, inspectionParameterCode string) { notYet(w) }

func (s *Server) CalculationMethodsUpdateCalculationMethod(w http.ResponseWriter, r *http.Request, inspectionObjectCode string, inspectionParameterCode string) { notYet(w) }

func (s *Server) CatalogListBrands(w http.ResponseWriter, r *http.Request, params genapi.CatalogListBrandsParams) { notYet(w) }

func (s *Server) CatalogCreateBrand(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) CatalogDeleteBrand(w http.ResponseWriter, r *http.Request, code string) { notYet(w) }

func (s *Server) CatalogUpdateBrand(w http.ResponseWriter, r *http.Request, code string) { notYet(w) }

func (s *Server) CatalogListGrades(w http.ResponseWriter, r *http.Request, params genapi.CatalogListGradesParams) { notYet(w) }

func (s *Server) CatalogCreateGrade(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) CatalogDeleteGrade(w http.ResponseWriter, r *http.Request, code string) { notYet(w) }

func (s *Server) CatalogUpdateGrade(w http.ResponseWriter, r *http.Request, code string) { notYet(w) }

func (s *Server) CatalogListModels(w http.ResponseWriter, r *http.Request, params genapi.CatalogListModelsParams) { notYet(w) }

func (s *Server) CatalogCreateModel(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) CatalogDeleteModel(w http.ResponseWriter, r *http.Request, code string) { notYet(w) }

func (s *Server) CatalogUpdateModel(w http.ResponseWriter, r *http.Request, code string) { notYet(w) }

func (s *Server) CatalogListSpecs(w http.ResponseWriter, r *http.Request, params genapi.CatalogListSpecsParams) { notYet(w) }

func (s *Server) CatalogCreateSpec(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) CatalogDeleteSpec(w http.ResponseWriter, r *http.Request, code string) { notYet(w) }

func (s *Server) CatalogUpdateSpec(w http.ResponseWriter, r *http.Request, code string) { notYet(w) }

func (s *Server) ContractsListContracts(w http.ResponseWriter, r *http.Request, params genapi.ContractsListContractsParams) { notYet(w) }

func (s *Server) ContractsDeleteContract(w http.ResponseWriter, r *http.Request, id string) { notYet(w) }

func (s *Server) ContractsGetContract(w http.ResponseWriter, r *http.Request, id string) { notYet(w) }

func (s *Server) ContractsUpdateContract(w http.ResponseWriter, r *http.Request, id string) { notYet(w) }

func (s *Server) InspectionDictionaryUnlinkObjectParameter(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) InspectionDictionaryListObjectParameterLinks(w http.ResponseWriter, r *http.Request, params genapi.InspectionDictionaryListObjectParameterLinksParams) { notYet(w) }

func (s *Server) InspectionDictionaryLinkObjectParameter(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) InspectionDictionaryUnlinkObjectStandard(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) InspectionDictionaryListObjectStandardLinks(w http.ResponseWriter, r *http.Request, params genapi.InspectionDictionaryListObjectStandardLinksParams) { notYet(w) }

func (s *Server) InspectionDictionaryLinkObjectStandard(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) InspectionDictionaryUnlinkSpecialtyObject(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) InspectionDictionaryListSpecialtyObjectLinks(w http.ResponseWriter, r *http.Request, params genapi.InspectionDictionaryListSpecialtyObjectLinksParams) { notYet(w) }

func (s *Server) InspectionDictionaryLinkSpecialtyObject(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) InspectionDictionaryUnlinkStandardParameter(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) InspectionDictionaryListStandardParameterLinks(w http.ResponseWriter, r *http.Request, params genapi.InspectionDictionaryListStandardParameterLinksParams) { notYet(w) }

func (s *Server) InspectionDictionaryLinkStandardParameter(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) InspectionDictionaryListObjects(w http.ResponseWriter, r *http.Request, params genapi.InspectionDictionaryListObjectsParams) { notYet(w) }

func (s *Server) InspectionDictionaryCreateObject(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) InspectionDictionaryDeleteObject(w http.ResponseWriter, r *http.Request, code string) { notYet(w) }

func (s *Server) InspectionDictionaryUpdateObject(w http.ResponseWriter, r *http.Request, code string) { notYet(w) }

func (s *Server) InspectionDictionaryListParameters(w http.ResponseWriter, r *http.Request, params genapi.InspectionDictionaryListParametersParams) { notYet(w) }

func (s *Server) InspectionDictionaryCreateParameter(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) InspectionDictionaryDeleteParameter(w http.ResponseWriter, r *http.Request, code string) { notYet(w) }

func (s *Server) InspectionDictionaryUpdateParameter(w http.ResponseWriter, r *http.Request, code string) { notYet(w) }

func (s *Server) InspectionDictionaryListSpecialties(w http.ResponseWriter, r *http.Request, params genapi.InspectionDictionaryListSpecialtiesParams) { notYet(w) }

func (s *Server) InspectionDictionaryCreateSpecialty(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) InspectionDictionaryDeleteSpecialty(w http.ResponseWriter, r *http.Request, code string) { notYet(w) }

func (s *Server) InspectionDictionaryUpdateSpecialty(w http.ResponseWriter, r *http.Request, code string) { notYet(w) }

func (s *Server) InspectionDictionaryListStandards(w http.ResponseWriter, r *http.Request, params genapi.InspectionDictionaryListStandardsParams) { notYet(w) }

func (s *Server) InspectionDictionaryCreateStandard(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) InspectionDictionaryDeleteStandard(w http.ResponseWriter, r *http.Request, code string) { notYet(w) }

func (s *Server) InspectionDictionaryUpdateStandard(w http.ResponseWriter, r *http.Request, code string) { notYet(w) }

func (s *Server) ParamInterfacesListParamInterfaces(w http.ResponseWriter, r *http.Request, params genapi.ParamInterfacesListParamInterfacesParams) { notYet(w) }

func (s *Server) ParamInterfacesCreateParamInterface(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) ParamInterfacesUnlinkParamInterface(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) ParamInterfacesListParamInterfaceLinks(w http.ResponseWriter, r *http.Request, params genapi.ParamInterfacesListParamInterfaceLinksParams) { notYet(w) }

func (s *Server) ParamInterfacesLinkParamInterface(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) ParamInterfacesDeleteParamInterface(w http.ResponseWriter, r *http.Request, code string) { notYet(w) }

func (s *Server) ParamInterfacesGetParamInterface(w http.ResponseWriter, r *http.Request, code string) { notYet(w) }

func (s *Server) ParamInterfacesUpdateParamInterface(w http.ResponseWriter, r *http.Request, code string) { notYet(w) }

func (s *Server) ReceiptsListReceipts(w http.ResponseWriter, r *http.Request, params genapi.ReceiptsListReceiptsParams) { notYet(w) }

func (s *Server) ReceiptsCreateReceipt(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) ReceiptsActFlowApprove(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) ReceiptsActFlowArchived(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) ReceiptsActFlowAssigning(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) ReceiptsActFlowDataEntry(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) ReceiptsActFlowIssuance(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) ReceiptsActFlowReceiving(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) ReceiptsActFlowReview(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) ReceiptsDeleteReceipt(w http.ResponseWriter, r *http.Request, id string) { notYet(w) }

func (s *Server) ReceiptsGetReceipt(w http.ResponseWriter, r *http.Request, id string) { notYet(w) }

func (s *Server) ReceiptsUpdateReceipt(w http.ResponseWriter, r *http.Request, id string) { notYet(w) }

func (s *Server) ReceiptsGetReceiptHistory(w http.ResponseWriter, r *http.Request, id string) { notYet(w) }

func (s *Server) ReceiptsAssignTask(w http.ResponseWriter, r *http.Request, id string) { notYet(w) }

func (s *Server) ReportNamesListReportNames(w http.ResponseWriter, r *http.Request, params genapi.ReportNamesListReportNamesParams) { notYet(w) }

func (s *Server) ReportNamesCreateReportName(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) ReportNamesUnlinkObjectReportName(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) ReportNamesListObjectReportNameLinks(w http.ResponseWriter, r *http.Request, params genapi.ReportNamesListObjectReportNameLinksParams) { notYet(w) }

func (s *Server) ReportNamesLinkObjectReportName(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) ReportNamesUnlinkReportNameParameter(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) ReportNamesListReportNameParameterLinks(w http.ResponseWriter, r *http.Request, params genapi.ReportNamesListReportNameParameterLinksParams) { notYet(w) }

func (s *Server) ReportNamesLinkReportNameParameter(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) ReportNamesUnlinkReportNameStandard(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) ReportNamesListReportNameStandardLinks(w http.ResponseWriter, r *http.Request, params genapi.ReportNamesListReportNameStandardLinksParams) { notYet(w) }

func (s *Server) ReportNamesLinkReportNameStandard(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) ReportNamesDeleteReportName(w http.ResponseWriter, r *http.Request, code string) { notYet(w) }

func (s *Server) ReportNamesGetReportName(w http.ResponseWriter, r *http.Request, code string) { notYet(w) }

func (s *Server) ReportNamesUpdateReportName(w http.ResponseWriter, r *http.Request, code string) { notYet(w) }

func (s *Server) SamplesListSamples(w http.ResponseWriter, r *http.Request, params genapi.SamplesListSamplesParams) { notYet(w) }

func (s *Server) SamplesCreateSample(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) SamplesDeleteSample(w http.ResponseWriter, r *http.Request, id string) { notYet(w) }

func (s *Server) SamplesGetSample(w http.ResponseWriter, r *http.Request, id string) { notYet(w) }

func (s *Server) SamplesUpdateSample(w http.ResponseWriter, r *http.Request, id string) { notYet(w) }

func (s *Server) SamplesUpdateSampleExt(w http.ResponseWriter, r *http.Request, id string) { notYet(w) }

func (s *Server) SummaryGetReportSummary(w http.ResponseWriter, r *http.Request, params genapi.SummaryGetReportSummaryParams) { notYet(w) }

func (s *Server) SummaryGetDashboardStats(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) TechnicalRequirementsListTechnicalRequirements(w http.ResponseWriter, r *http.Request, params genapi.TechnicalRequirementsListTechnicalRequirementsParams) { notYet(w) }

func (s *Server) TechnicalRequirementsCreateTechnicalRequirement(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) TechnicalRequirementsDeleteTechnicalRequirement(w http.ResponseWriter, r *http.Request, inspectionObjectCode string, inspectionParameterCode string, judgmentStandardCode string) { notYet(w) }

func (s *Server) TechnicalRequirementsGetTechnicalRequirement(w http.ResponseWriter, r *http.Request, inspectionObjectCode string, inspectionParameterCode string, judgmentStandardCode string) { notYet(w) }

func (s *Server) TechnicalRequirementsUpdateTechnicalRequirement(w http.ResponseWriter, r *http.Request, inspectionObjectCode string, inspectionParameterCode string, judgmentStandardCode string) { notYet(w) }

func (s *Server) TestRecordsListTestRecords(w http.ResponseWriter, r *http.Request, params genapi.TestRecordsListTestRecordsParams) { notYet(w) }

func (s *Server) TestRecordsCreateTestRecord(w http.ResponseWriter, r *http.Request) { notYet(w) }

func (s *Server) TestRecordsDeleteTestRecord(w http.ResponseWriter, r *http.Request, id string) { notYet(w) }

func (s *Server) TestRecordsGetTestRecord(w http.ResponseWriter, r *http.Request, id string) { notYet(w) }

func (s *Server) TestRecordsUpdateTestRecord(w http.ResponseWriter, r *http.Request, id string) { notYet(w) }

func (s *Server) TestRecordsSetVerdict(w http.ResponseWriter, r *http.Request, id string) { notYet(w) }

func (s *Server) ContractsCreateContract(w http.ResponseWriter, r *http.Request) {
	var req genapi.CreateContractRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	// 手写层消费生成模型的可选字段（*string）——契约改必填后此解引用点即编译红线
	// 上游跟进（ch009 B1 正向闭环）：契约改必填后字段由 *string 变 string，手写层同步改为值类型处理
	loc := req.ProjectLocation
	fmt.Fprintf(w, "contract created, projectLocation="+loc)
}
