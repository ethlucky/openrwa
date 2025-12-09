// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package contracts

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// RWAIdentityRegistryMetaData contains all meta data concerning the RWAIdentityRegistry contract.
var RWAIdentityRegistryMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"function\",\"name\":\"KYC_VERIFIED_TOPIC\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"addAgent\",\"inputs\":[{\"name\":\"_agent\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"addVerifiedUser\",\"inputs\":[{\"name\":\"_user\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_country\",\"type\":\"uint16\",\"internalType\":\"uint16\"},{\"name\":\"_identityHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"_identity\",\"type\":\"address\",\"internalType\":\"contractIIdentity\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"batchRegisterIdentity\",\"inputs\":[{\"name\":\"_userAddresses\",\"type\":\"address[]\",\"internalType\":\"address[]\"},{\"name\":\"_identities\",\"type\":\"address[]\",\"internalType\":\"contractIIdentity[]\"},{\"name\":\"_countries\",\"type\":\"uint16[]\",\"internalType\":\"uint16[]\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"contains\",\"inputs\":[{\"name\":\"_userAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"deleteIdentity\",\"inputs\":[{\"name\":\"_userAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"getUserDetails\",\"inputs\":[{\"name\":\"_user\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"country\",\"type\":\"uint16\",\"internalType\":\"uint16\"},{\"name\":\"hash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"verified\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"identity\",\"inputs\":[{\"name\":\"_userAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIIdentity\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"identityHash\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"identityStorage\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIIdentityRegistryStorage\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"init\",\"inputs\":[{\"name\":\"_trustedIssuersRegistry\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_claimTopicsRegistry\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_identityStorage\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"investorCountry\",\"inputs\":[{\"name\":\"_userAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint16\",\"internalType\":\"uint16\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"isAgent\",\"inputs\":[{\"name\":\"_agent\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"isUserVerified\",\"inputs\":[{\"name\":\"_user\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"isVerified\",\"inputs\":[{\"name\":\"_userAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"issuersRegistry\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractITrustedIssuersRegistry\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"kycManager\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"owner\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"registerIdentity\",\"inputs\":[{\"name\":\"_userAddress\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_identity\",\"type\":\"address\",\"internalType\":\"contractIIdentity\"},{\"name\":\"_country\",\"type\":\"uint16\",\"internalType\":\"uint16\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"removeAgent\",\"inputs\":[{\"name\":\"_agent\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"removeVerifiedUser\",\"inputs\":[{\"name\":\"_userAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"renounceOwnership\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setClaimTopicsRegistry\",\"inputs\":[{\"name\":\"_claimTopicsRegistry\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setIdentityRegistryStorage\",\"inputs\":[{\"name\":\"_identityRegistryStorage\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setKYCManager\",\"inputs\":[{\"name\":\"_kycManager\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setTrustedIssuersRegistry\",\"inputs\":[{\"name\":\"_trustedIssuersRegistry\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"topicsRegistry\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIClaimTopicsRegistry\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"transferOwnership\",\"inputs\":[{\"name\":\"newOwner\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"updateCountry\",\"inputs\":[{\"name\":\"_userAddress\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_country\",\"type\":\"uint16\",\"internalType\":\"uint16\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"updateIdentity\",\"inputs\":[{\"name\":\"_userAddress\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_identity\",\"type\":\"address\",\"internalType\":\"contractIIdentity\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"userCountry\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint16\",\"internalType\":\"uint16\"}],\"stateMutability\":\"view\"},{\"type\":\"event\",\"name\":\"AgentAdded\",\"inputs\":[{\"name\":\"_agent\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"AgentRemoved\",\"inputs\":[{\"name\":\"_agent\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"ClaimTopicsRegistrySet\",\"inputs\":[{\"name\":\"claimTopicsRegistry\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"CountryUpdated\",\"inputs\":[{\"name\":\"investorAddress\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"country\",\"type\":\"uint16\",\"indexed\":true,\"internalType\":\"uint16\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"IdentityRegistered\",\"inputs\":[{\"name\":\"investorAddress\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"identity\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"contractIIdentity\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"IdentityRemoved\",\"inputs\":[{\"name\":\"investorAddress\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"identity\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"contractIIdentity\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"IdentityStorageSet\",\"inputs\":[{\"name\":\"identityStorage\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"IdentityUpdated\",\"inputs\":[{\"name\":\"oldIdentity\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"contractIIdentity\"},{\"name\":\"newIdentity\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"contractIIdentity\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Initialized\",\"inputs\":[{\"name\":\"version\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"uint8\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"KYCManagerUpdated\",\"inputs\":[{\"name\":\"oldManager\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newManager\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OwnershipTransferred\",\"inputs\":[{\"name\":\"previousOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"TrustedIssuersRegistrySet\",\"inputs\":[{\"name\":\"trustedIssuersRegistry\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"UserRemoved\",\"inputs\":[{\"name\":\"user\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"UserVerified\",\"inputs\":[{\"name\":\"user\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"country\",\"type\":\"uint16\",\"indexed\":false,\"internalType\":\"uint16\"},{\"name\":\"identityHash\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"}],\"anonymous\":false}]",
	Bin: "0x6080806040523461001657611d4f908161001c8239f35b600080fdfe6080604081815260048036101561001557600080fd5b600092833560e01c908163184b9559146110a7575080631ffbb0641461108157806320cae2021461104957806325cb98d514610f3b57806326d941ae14610ed357806337e0559014610e695780633b239a7f14610db05780633b3e12f414610d87578063454a03e014610cbc5780634836d58614610b625780635dbe47e814610b3c578063653dc9f1146109c7578063670af6a91461095f5780636dbff38614610943578063715018a6146108e55780637afea44f146108bc5780637e42683b1461080c57806384e79842146107385780638da5cb5b1461070f5780638e098ca11461064957806397a6278e1461056d578063a8d29d1d146104a9578063ace417e014610425578063b4f3fcb7146103fc578063b9209e33146103cd578063cc3d967b14610318578063e744d789146102ad578063e8d7da1f14610270578063f0eb5e5414610239578063f11abfd81461020c5763f2fde38b1461017857600080fd5b34610208576020366003190112610208576101916112d1565b9161019a611c39565b6001600160a01b038316156101b657836101b384611c91565b80f35b906020608492519162461bcd60e51b8352820152602660248201527f4f776e61626c653a206e6577206f776e657220697320746865207a65726f206160448201526564647265737360d01b6064820152fd5b8280fd5b50503461023557816003193601126102355760685490516001600160a01b039091168152602090f35b5080fd5b5050346102355760203660031901126102355760209061025f61025a6112d1565b611adc565b90516001600160a01b039091168152f35b5050346102355760203660031901126102355760209161ffff9082906001600160a01b0361029c6112d1565b168152609a85522054169051908152f35b8334610315576020366003190112610315576102c76112d1565b6102cf611c39565b606780546001600160a01b0319166001600160a01b039290921691821790557f1b98cb79e6f73020175fe87333f1b91ad6a881519c0afe30340c2599b2b4bde08280a280f35b80fd5b50903461020857602091826003193601126103c9576001600160a01b0361033d6112d1565b16808552609a845261ffff838620541693609b8152838620549184519363b9209e3360e01b85528401528083602481305afa9283156103bf5760609693610390575b508351948552840152151590820152f35b816103b19294503d85116103b8575b6103a98183611463565b810190611538565b913861037f565b503d61039f565b84513d88823e3d90fd5b8380fd5b505034610235576020366003190112610235576020906103f36103ee6112d1565b611575565b90519015158152f35b50503461023557816003193601126102355760675490516001600160a01b039091168152602090f35b509034610208576020366003190112610208576104406112d1565b815163b9209e3360e01b81526001600160a01b0390911692810192909252602082602481305afa91821561049f5760209392610480575b50519015158152f35b610498919250833d81116103b8576103a98183611463565b9038610477565b81513d85823e3d90fd5b509034610208576020366003190112610208576104c46112d1565b6104d56104d033611b66565b6113d6565b836104df82611adc565b6068546001600160a01b039491939085169190823b156103c9578560248592838551968794859363cf191bcd60e01b855216809c8401525af19081156105645750610550575b505016907f59d6590e225b81befe259af056324092801080acbb7feab310eb34678871f3278380a380f35b61055990611439565b6103c9578338610525565b513d84823e3d90fd5b5034610208576020366003190112610208576105876112d1565b90610590611c39565b6001600160a01b038216926105a684151561133f565b6105af83611b66565b156105fc5750506001600160a01b03166000908152606560205260409020805460ff191690557fed9c8ad8d5a0a66898ea49d2956929c93ae2e8bd50281b2ed897c5d1a6737e0b8280a280f35b906020608492519162461bcd60e51b8352820152602160248201527f526f6c65733a206163636f756e7420646f6573206e6f74206861766520726f6c6044820152606560f81b6064820152fd5b50346102085781600319360112610208576106626112d1565b918361066c6112e7565b926106796104d033611b66565b61068285611adc565b9260018060a01b0394856068541696873b1561070b57604487918683819587519889968795637402e7c360e11b87521690850152169a8b60248401525af190811561056457506106f7575b5050167fe98082932c8056a0f514da9104e4a66bc2cbaef102ad59d90c4b24220ebf60108380a380f35b61070090611439565b6103c95783386106cd565b8480fd5b50503461023557816003193601126102355760335490516001600160a01b039091168152602090f35b5034610208576020366003190112610208576107526112d1565b9061075b611c39565b6001600160a01b0382169261077184151561133f565b61077a83611b66565b6107c95750506001600160a01b03166000908152606560205260409020805460ff191660011790557ff68e73cec97f2d70aa641fb26e87a4383686e2efacb648f2165aeb02ac562ec58280a280f35b906020606492519162461bcd60e51b8352820152601f60248201527f526f6c65733a206163636f756e7420616c72656164792068617320726f6c65006044820152fd5b5090346102085760209283600319360112610315578361082a6112d1565b6068548451631c9f84ef60e21b81526001600160a01b039283169681019690965285916024918391165afa9283156108b0578193610870575b505061ffff905191168152f35b909192508381813d83116108a9575b6108898183611463565b8101031261023557519061ffff8216820361031557509061ffff38610863565b503d61087f565b509051903d90823e3d90fd5b505034610235578160031936011261023557609c5490516001600160a01b039091168152602090f35b83346103155780600319360112610315576108fe611c39565b603380546001600160a01b031981169091556000906001600160a01b03167f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e08280a380f35b5050346102355781600319360112610235576020905160018152f35b8334610315576020366003190112610315576109796112d1565b610981611c39565b606680546001600160a01b0319166001600160a01b039290921691821790557f7170bf15b246e880b2369cd7c67d057760d8a35149e8c64dde91efa22bcc76d08280a280f35b50346102085760603660031901126102085767ffffffffffffffff90803582811161070b576109f9903690830161130e565b92909385602492833581811161020857610a16903690870161130e565b95604492833590811161070b57610a30903690830161130e565b9098855b818110610a3f578680f35b610a4a81838e6113b0565b356001600160a01b038181169291839003610b2657610a6a828d896113b0565b3590808216809203610b3857610a82838f88906113b0565b359061ffff8216809203610b3457610a9c6104d033611b66565b6068541690813b15610b3457846064898f948f908f958f89889451998a98899763a53410dd60e01b89528801528601528401525af18015610b2a57908a91610b12575b50927f6ae73635c50d24a45af6fbd5e016ac4bed179addbc8bf24e04ff0fcc6d33af1984610b0d95a361138b565b610a34565b610b1b90611439565b610b26578838610adf565b8880fd5b8b513d8c823e3d90fd5b8a80fd5b8980fd5b505034610235576020366003190112610235576020906103f3610b5d6112d1565b611aba565b50903461020857608036600319011261020857610b7d6112d1565b90610b866112fd565b6001600160a01b03939092606435858116926044359291849003610cb75786889281609c541633148015610caa575b610bbe90611cda565b1696878352609a60205261ffff8684209716968761ffff19825416179055609b6020528386842055610bf26104d033611b66565b6068541690813b15610208578760648492838951958694859363a53410dd60e01b85528401528960248401528b60448401525af18015610ca057610c88575b50507fa3c7f65a88e1b403c88fde997f6c3fc9747865dc6b84a7e5ffe22624feef40f393835192867f6ae73635c50d24a45af6fbd5e016ac4bed179addbc8bf24e04ff0fcc6d33af198980a382526020820152a280f35b610c9190611439565b610c9c578538610c31565b8580fd5b85513d84823e3d90fd5b5060335482163314610bb5565b600080fd5b503461020857606036600319011261020857610cd66112d1565b610cde6112e7565b6044359361ffff8516809503610cb7578592610cfc6104d033611b66565b6068546001600160a01b03908116803b15610c9c57859283606492848751988996879563a53410dd60e01b875216809c860152169a8b602485015260448401525af19081156105645750610d73575b50807f6ae73635c50d24a45af6fbd5e016ac4bed179addbc8bf24e04ff0fcc6d33af1991a380f35b610d7c90611439565b610208578238610d4b565b50503461023557816003193601126102355760665490516001600160a01b039091168152602090f35b503461020857816003193601126102085782610dca6112d1565b92610dd36112fd565b90610de06104d033611b66565b6068546001600160a01b039081169590863b1561070b57604485928361ffff86519788958694639f3418d560e01b865216809b85015216998a60248401525af19081156105645750610e55575b50807f04ed3b726495c2dca1ff1215d9ca54e1a4030abb5e82b0f6ce55702416cee85391a380f35b610e5e90611439565b610208578238610e2d565b833461031557602036600319011261031557610e836112d1565b610e8b611c39565b609c546001600160a01b0391821691829082167f9412ed1ce06b5194d9706839faa4eda1a46d8a47ce88d53d09076dc450c26c648580a36001600160a01b03191617609c5580f35b833461031557602036600319011261031557610eed6112d1565b610ef5611c39565b606880546001600160a01b0319166001600160a01b039290921691821790557f2fa8b95c1db7afe99e3398f3792f008135cedc1fa26b0bb2ecd2352cd166d53c8280a280f35b50903461020857602036600319011261020857610f566112d1565b609c546001600160a01b03919082163314801561103c575b610f7790611cda565b610f8081611adc565b9085836068541691823b156102355760248591838851958694859363cf191bcd60e01b855216809b8401525af180156103bf57611025575b5084929116837f59d6590e225b81befe259af056324092801080acbb7feab310eb34678871f3278480a3828252609a60205280822061ffff198154169055609b6020528120557fe9dce8c992623ce791725b21e857e33248d1f190a25b5168313420eebdaae99d8280a280f35b611033909591939295611439565b93909138610fb8565b5060335482163314610f6e565b5050346102355760203660031901126102355760209181906001600160a01b036110716112d1565b168152609b845220549051908152f35b505034610235576020366003190112610235576020906103f36110a26112d1565b611b66565b9050346103c95760603660031901126103c9576110c26112d1565b906110cb6112e7565b906044359260018060a01b03918285168095036112cd5787549060ff8260081c1615968780986112c0575b80156112a9575b1561125157505060ff198116600117885582919086611240575b50169182151580611235575b8061122c575b6111329061133f565b16826bffffffffffffffffffffffff60a01b828160665416176066558381606754161760675560685416176068557f7170bf15b246e880b2369cd7c67d057760d8a35149e8c64dde91efa22bcc76d08680a27f1b98cb79e6f73020175fe87333f1b91ad6a881519c0afe30340c2599b2b4bde08580a27f2fa8b95c1db7afe99e3398f3792f008135cedc1fa26b0bb2ecd2352cd166d53c8480a26111e560ff845460081c166111e081611bd9565b611bd9565b6111ee33611c91565b6111f6575080f35b60207f7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb38474024989161ff001984541684555160018152a180f35b50831515611129565b508181161515611123565b61ffff191661010117885538611117565b62461bcd60e51b8252602090820152602e60248201527f496e697469616c697a61626c653a20636f6e747261637420697320616c72656160448201526d191e481a5b9a5d1a585b1a5e995960921b6064820152608490fd5b50303b1580156110fd5750600160ff8416146110fd565b50600160ff8416106110f6565b8780fd5b600435906001600160a01b0382168203610cb757565b602435906001600160a01b0382168203610cb757565b6024359061ffff82168203610cb757565b9181601f84011215610cb75782359167ffffffffffffffff8311610cb7576020808501948460051b010111610cb757565b1561134657565b60405162461bcd60e51b815260206004820152601f60248201527f696e76616c696420617267756d656e74202d207a65726f2061646472657373006044820152606490fd5b600019811461139a5760010190565b634e487b7160e01b600052601160045260246000fd5b91908110156113c05760051b0190565b634e487b7160e01b600052603260045260246000fd5b156113dd57565b60405162461bcd60e51b815260206004820152602e60248201527f4167656e74526f6c653a2063616c6c657220646f6573206e6f7420686176652060448201526d746865204167656e7420726f6c6560901b6064820152608490fd5b67ffffffffffffffff811161144d57604052565b634e487b7160e01b600052604160045260246000fd5b90601f8019910116810190811067ffffffffffffffff82111761144d57604052565b67ffffffffffffffff811161144d5760051b60200190565b80518210156113c05760209160051b010190565b60005b8381106114c45750506000910152565b81810151838201526020016114b4565b9092919267ffffffffffffffff811161144d57604051916114ff601f8301601f191660200184611463565b829482845282820111610cb75760206115199301906114b1565b565b9080601f83011215610cb7578151611535926020016114d4565b90565b90816020910312610cb757518015158103610cb75790565b90602091611569815180928185528580860191016114b1565b601f01601f1916010190565b6001600160a01b03918261158883611adc565b1615611ab257826066541660408051809581936337c2758160e21b835260009283916004998a915afa938415611aa8578294611a16575b50835115611a0a5781908060675416955b85518310156119fc576115e3838761149d565b51908551916352c111d160e01b83528a83015284826024818b5afa9182156119f2578592611953575b5081519788156119455761161f89611485565b9861162c88519a8b611463565b808a5261163b601f1991611485565b013660208b0137855b83518110156116bf5784611658828661149d565b5116611664878b61149d565b51895190602082019283528a8201528981526060810181811067ffffffffffffffff8211176116ac578a525190206116a791906116a1828d61149d565b5261138b565b611644565b634e487b7160e01b8a5260418f5260248afd5b50909994979592989150875b865181101561192b57896116de84611adc565b16896116ea838a61149d565b51602487518094819363c9100bcb60e01b83528c8301525afa8015611921578786928d8d8d898c968384968592611860575b50611727898561149d565b510361183a57611779859461174a60209a61174461178b96611adc565b9661149d565b519a519a8b998a98899763604b4d3760e11b895216908701526024860152608060448601526084850190611550565b83810360031901606485015290611550565b0392165afa8a9181611819575b506117e05750865160001981019081116117cd5781146117c0576117bb9061138b565b6116cb565b5050505050505050905090565b634e487b7160e01b8a526011875260248afd5b80611810575b15806117fa575b6117c0576117bb9061138b565b50865160001981019081116117cd5781146117ed565b875191506117e6565b61183391925060203d6020116103b8576103a98183611463565b9038611798565b505050505050505050865160001981019081116117cd5781146117c0576117bb9061138b565b99505050505050505050503d808b833e61187a8183611463565b81019060c081830312610b3457805186820151908d8216820361191d5760608301519367ffffffffffffffff9485811161191557816118ba91860161151b565b94608085015181811161191957826118d391870161151b565b9460a0810151918211611919570181601f8201121561191557938f91898f91958c98958f978f999081602061190a935191016114d4565b50909593903861171c565b8e80fd5b8f80fd5b8c80fd5b85513d8c823e3d90fd5b509261193e91989295509896939861138b565b91956115d0565b509850505050935050505090565b9091503d8086833e6119658183611463565b81019060209081818403126119ee5780519067ffffffffffffffff82116112cd57019180601f840112156119ee57825161199e81611485565b936119ab8a519586611463565b818552838086019260051b820101928311610b26578301905b8282106119d65750505050903861160c565b81518781168103610b385781529083019083016119c4565b8680fd5b86513d87823e3d90fd5b975050505050505050600190565b50505050915050600190565b9093503d8083833e611a288183611463565b81019060209081818403126103c95780519067ffffffffffffffff821161070b57019180601f840112156103c9578251611a6181611485565b93611a6e87519586611463565b818552838086019260051b820101928311610c9c578301905b828210611a99575050505092386115bf565b81518152908301908301611a87565b83513d84823e3d90fd5b915050600090565b6001600160a01b0390611acc90611adc565b1615611ad757600190565b600090565b606854604051637988d3a560e01b81526001600160a01b039283166004820152906020908290602490829086165afa908115611b5a57600091611b20575b50905090565b6020813d8211611b52575b81611b3860209383611463565b810103126102355751918216820361031557508038611b1a565b3d9150611b2b565b6040513d6000823e3d90fd5b6001600160a01b03168015611b8957600052606560205260ff6040600020541690565b60405162461bcd60e51b815260206004820152602260248201527f526f6c65733a206163636f756e7420697320746865207a65726f206164647265604482015261737360f01b6064820152608490fd5b15611be057565b60405162461bcd60e51b815260206004820152602b60248201527f496e697469616c697a61626c653a20636f6e7472616374206973206e6f74206960448201526a6e697469616c697a696e6760a81b6064820152608490fd5b6033546001600160a01b03163303611c4d57565b606460405162461bcd60e51b815260206004820152602060248201527f4f776e61626c653a2063616c6c6572206973206e6f7420746865206f776e65726044820152fd5b603380546001600160a01b039283166001600160a01b0319821681179092559091167f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0600080a3565b15611ce157565b60405162461bcd60e51b815260206004820152601060248201526f27b7363c9025aca19026b0b730b3b2b960811b6044820152606490fdfea26469706673582212202858f9a18daa21b42af5a72b73d643ab430c018cbf4dedf56d726d53ad84f92764736f6c63430008110033",
}

// RWAIdentityRegistryABI is the input ABI used to generate the binding from.
// Deprecated: Use RWAIdentityRegistryMetaData.ABI instead.
var RWAIdentityRegistryABI = RWAIdentityRegistryMetaData.ABI

// RWAIdentityRegistryBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use RWAIdentityRegistryMetaData.Bin instead.
var RWAIdentityRegistryBin = RWAIdentityRegistryMetaData.Bin

// DeployRWAIdentityRegistry deploys a new Ethereum contract, binding an instance of RWAIdentityRegistry to it.
func DeployRWAIdentityRegistry(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *RWAIdentityRegistry, error) {
	parsed, err := RWAIdentityRegistryMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(RWAIdentityRegistryBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &RWAIdentityRegistry{RWAIdentityRegistryCaller: RWAIdentityRegistryCaller{contract: contract}, RWAIdentityRegistryTransactor: RWAIdentityRegistryTransactor{contract: contract}, RWAIdentityRegistryFilterer: RWAIdentityRegistryFilterer{contract: contract}}, nil
}

// RWAIdentityRegistry is an auto generated Go binding around an Ethereum contract.
type RWAIdentityRegistry struct {
	RWAIdentityRegistryCaller     // Read-only binding to the contract
	RWAIdentityRegistryTransactor // Write-only binding to the contract
	RWAIdentityRegistryFilterer   // Log filterer for contract events
}

// RWAIdentityRegistryCaller is an auto generated read-only Go binding around an Ethereum contract.
type RWAIdentityRegistryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RWAIdentityRegistryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type RWAIdentityRegistryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RWAIdentityRegistryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type RWAIdentityRegistryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RWAIdentityRegistrySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type RWAIdentityRegistrySession struct {
	Contract     *RWAIdentityRegistry // Generic contract binding to set the session for
	CallOpts     bind.CallOpts        // Call options to use throughout this session
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// RWAIdentityRegistryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type RWAIdentityRegistryCallerSession struct {
	Contract *RWAIdentityRegistryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts              // Call options to use throughout this session
}

// RWAIdentityRegistryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type RWAIdentityRegistryTransactorSession struct {
	Contract     *RWAIdentityRegistryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts              // Transaction auth options to use throughout this session
}

// RWAIdentityRegistryRaw is an auto generated low-level Go binding around an Ethereum contract.
type RWAIdentityRegistryRaw struct {
	Contract *RWAIdentityRegistry // Generic contract binding to access the raw methods on
}

// RWAIdentityRegistryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type RWAIdentityRegistryCallerRaw struct {
	Contract *RWAIdentityRegistryCaller // Generic read-only contract binding to access the raw methods on
}

// RWAIdentityRegistryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type RWAIdentityRegistryTransactorRaw struct {
	Contract *RWAIdentityRegistryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewRWAIdentityRegistry creates a new instance of RWAIdentityRegistry, bound to a specific deployed contract.
func NewRWAIdentityRegistry(address common.Address, backend bind.ContractBackend) (*RWAIdentityRegistry, error) {
	contract, err := bindRWAIdentityRegistry(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &RWAIdentityRegistry{RWAIdentityRegistryCaller: RWAIdentityRegistryCaller{contract: contract}, RWAIdentityRegistryTransactor: RWAIdentityRegistryTransactor{contract: contract}, RWAIdentityRegistryFilterer: RWAIdentityRegistryFilterer{contract: contract}}, nil
}

// NewRWAIdentityRegistryCaller creates a new read-only instance of RWAIdentityRegistry, bound to a specific deployed contract.
func NewRWAIdentityRegistryCaller(address common.Address, caller bind.ContractCaller) (*RWAIdentityRegistryCaller, error) {
	contract, err := bindRWAIdentityRegistry(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &RWAIdentityRegistryCaller{contract: contract}, nil
}

// NewRWAIdentityRegistryTransactor creates a new write-only instance of RWAIdentityRegistry, bound to a specific deployed contract.
func NewRWAIdentityRegistryTransactor(address common.Address, transactor bind.ContractTransactor) (*RWAIdentityRegistryTransactor, error) {
	contract, err := bindRWAIdentityRegistry(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &RWAIdentityRegistryTransactor{contract: contract}, nil
}

// NewRWAIdentityRegistryFilterer creates a new log filterer instance of RWAIdentityRegistry, bound to a specific deployed contract.
func NewRWAIdentityRegistryFilterer(address common.Address, filterer bind.ContractFilterer) (*RWAIdentityRegistryFilterer, error) {
	contract, err := bindRWAIdentityRegistry(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &RWAIdentityRegistryFilterer{contract: contract}, nil
}

// bindRWAIdentityRegistry binds a generic wrapper to an already deployed contract.
func bindRWAIdentityRegistry(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := RWAIdentityRegistryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_RWAIdentityRegistry *RWAIdentityRegistryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _RWAIdentityRegistry.Contract.RWAIdentityRegistryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_RWAIdentityRegistry *RWAIdentityRegistryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.RWAIdentityRegistryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_RWAIdentityRegistry *RWAIdentityRegistryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.RWAIdentityRegistryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_RWAIdentityRegistry *RWAIdentityRegistryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _RWAIdentityRegistry.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.contract.Transact(opts, method, params...)
}

// KYCVERIFIEDTOPIC is a free data retrieval call binding the contract method 0x6dbff386.
//
// Solidity: function KYC_VERIFIED_TOPIC() view returns(uint256)
func (_RWAIdentityRegistry *RWAIdentityRegistryCaller) KYCVERIFIEDTOPIC(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RWAIdentityRegistry.contract.Call(opts, &out, "KYC_VERIFIED_TOPIC")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// KYCVERIFIEDTOPIC is a free data retrieval call binding the contract method 0x6dbff386.
//
// Solidity: function KYC_VERIFIED_TOPIC() view returns(uint256)
func (_RWAIdentityRegistry *RWAIdentityRegistrySession) KYCVERIFIEDTOPIC() (*big.Int, error) {
	return _RWAIdentityRegistry.Contract.KYCVERIFIEDTOPIC(&_RWAIdentityRegistry.CallOpts)
}

// KYCVERIFIEDTOPIC is a free data retrieval call binding the contract method 0x6dbff386.
//
// Solidity: function KYC_VERIFIED_TOPIC() view returns(uint256)
func (_RWAIdentityRegistry *RWAIdentityRegistryCallerSession) KYCVERIFIEDTOPIC() (*big.Int, error) {
	return _RWAIdentityRegistry.Contract.KYCVERIFIEDTOPIC(&_RWAIdentityRegistry.CallOpts)
}

// Contains is a free data retrieval call binding the contract method 0x5dbe47e8.
//
// Solidity: function contains(address _userAddress) view returns(bool)
func (_RWAIdentityRegistry *RWAIdentityRegistryCaller) Contains(opts *bind.CallOpts, _userAddress common.Address) (bool, error) {
	var out []interface{}
	err := _RWAIdentityRegistry.contract.Call(opts, &out, "contains", _userAddress)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Contains is a free data retrieval call binding the contract method 0x5dbe47e8.
//
// Solidity: function contains(address _userAddress) view returns(bool)
func (_RWAIdentityRegistry *RWAIdentityRegistrySession) Contains(_userAddress common.Address) (bool, error) {
	return _RWAIdentityRegistry.Contract.Contains(&_RWAIdentityRegistry.CallOpts, _userAddress)
}

// Contains is a free data retrieval call binding the contract method 0x5dbe47e8.
//
// Solidity: function contains(address _userAddress) view returns(bool)
func (_RWAIdentityRegistry *RWAIdentityRegistryCallerSession) Contains(_userAddress common.Address) (bool, error) {
	return _RWAIdentityRegistry.Contract.Contains(&_RWAIdentityRegistry.CallOpts, _userAddress)
}

// GetUserDetails is a free data retrieval call binding the contract method 0xcc3d967b.
//
// Solidity: function getUserDetails(address _user) view returns(uint16 country, bytes32 hash, bool verified)
func (_RWAIdentityRegistry *RWAIdentityRegistryCaller) GetUserDetails(opts *bind.CallOpts, _user common.Address) (struct {
	Country  uint16
	Hash     [32]byte
	Verified bool
}, error) {
	var out []interface{}
	err := _RWAIdentityRegistry.contract.Call(opts, &out, "getUserDetails", _user)

	outstruct := new(struct {
		Country  uint16
		Hash     [32]byte
		Verified bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Country = *abi.ConvertType(out[0], new(uint16)).(*uint16)
	outstruct.Hash = *abi.ConvertType(out[1], new([32]byte)).(*[32]byte)
	outstruct.Verified = *abi.ConvertType(out[2], new(bool)).(*bool)

	return *outstruct, err

}

// GetUserDetails is a free data retrieval call binding the contract method 0xcc3d967b.
//
// Solidity: function getUserDetails(address _user) view returns(uint16 country, bytes32 hash, bool verified)
func (_RWAIdentityRegistry *RWAIdentityRegistrySession) GetUserDetails(_user common.Address) (struct {
	Country  uint16
	Hash     [32]byte
	Verified bool
}, error) {
	return _RWAIdentityRegistry.Contract.GetUserDetails(&_RWAIdentityRegistry.CallOpts, _user)
}

// GetUserDetails is a free data retrieval call binding the contract method 0xcc3d967b.
//
// Solidity: function getUserDetails(address _user) view returns(uint16 country, bytes32 hash, bool verified)
func (_RWAIdentityRegistry *RWAIdentityRegistryCallerSession) GetUserDetails(_user common.Address) (struct {
	Country  uint16
	Hash     [32]byte
	Verified bool
}, error) {
	return _RWAIdentityRegistry.Contract.GetUserDetails(&_RWAIdentityRegistry.CallOpts, _user)
}

// Identity is a free data retrieval call binding the contract method 0xf0eb5e54.
//
// Solidity: function identity(address _userAddress) view returns(address)
func (_RWAIdentityRegistry *RWAIdentityRegistryCaller) Identity(opts *bind.CallOpts, _userAddress common.Address) (common.Address, error) {
	var out []interface{}
	err := _RWAIdentityRegistry.contract.Call(opts, &out, "identity", _userAddress)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Identity is a free data retrieval call binding the contract method 0xf0eb5e54.
//
// Solidity: function identity(address _userAddress) view returns(address)
func (_RWAIdentityRegistry *RWAIdentityRegistrySession) Identity(_userAddress common.Address) (common.Address, error) {
	return _RWAIdentityRegistry.Contract.Identity(&_RWAIdentityRegistry.CallOpts, _userAddress)
}

// Identity is a free data retrieval call binding the contract method 0xf0eb5e54.
//
// Solidity: function identity(address _userAddress) view returns(address)
func (_RWAIdentityRegistry *RWAIdentityRegistryCallerSession) Identity(_userAddress common.Address) (common.Address, error) {
	return _RWAIdentityRegistry.Contract.Identity(&_RWAIdentityRegistry.CallOpts, _userAddress)
}

// IdentityHash is a free data retrieval call binding the contract method 0x20cae202.
//
// Solidity: function identityHash(address ) view returns(bytes32)
func (_RWAIdentityRegistry *RWAIdentityRegistryCaller) IdentityHash(opts *bind.CallOpts, arg0 common.Address) ([32]byte, error) {
	var out []interface{}
	err := _RWAIdentityRegistry.contract.Call(opts, &out, "identityHash", arg0)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// IdentityHash is a free data retrieval call binding the contract method 0x20cae202.
//
// Solidity: function identityHash(address ) view returns(bytes32)
func (_RWAIdentityRegistry *RWAIdentityRegistrySession) IdentityHash(arg0 common.Address) ([32]byte, error) {
	return _RWAIdentityRegistry.Contract.IdentityHash(&_RWAIdentityRegistry.CallOpts, arg0)
}

// IdentityHash is a free data retrieval call binding the contract method 0x20cae202.
//
// Solidity: function identityHash(address ) view returns(bytes32)
func (_RWAIdentityRegistry *RWAIdentityRegistryCallerSession) IdentityHash(arg0 common.Address) ([32]byte, error) {
	return _RWAIdentityRegistry.Contract.IdentityHash(&_RWAIdentityRegistry.CallOpts, arg0)
}

// IdentityStorage is a free data retrieval call binding the contract method 0xf11abfd8.
//
// Solidity: function identityStorage() view returns(address)
func (_RWAIdentityRegistry *RWAIdentityRegistryCaller) IdentityStorage(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RWAIdentityRegistry.contract.Call(opts, &out, "identityStorage")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// IdentityStorage is a free data retrieval call binding the contract method 0xf11abfd8.
//
// Solidity: function identityStorage() view returns(address)
func (_RWAIdentityRegistry *RWAIdentityRegistrySession) IdentityStorage() (common.Address, error) {
	return _RWAIdentityRegistry.Contract.IdentityStorage(&_RWAIdentityRegistry.CallOpts)
}

// IdentityStorage is a free data retrieval call binding the contract method 0xf11abfd8.
//
// Solidity: function identityStorage() view returns(address)
func (_RWAIdentityRegistry *RWAIdentityRegistryCallerSession) IdentityStorage() (common.Address, error) {
	return _RWAIdentityRegistry.Contract.IdentityStorage(&_RWAIdentityRegistry.CallOpts)
}

// InvestorCountry is a free data retrieval call binding the contract method 0x7e42683b.
//
// Solidity: function investorCountry(address _userAddress) view returns(uint16)
func (_RWAIdentityRegistry *RWAIdentityRegistryCaller) InvestorCountry(opts *bind.CallOpts, _userAddress common.Address) (uint16, error) {
	var out []interface{}
	err := _RWAIdentityRegistry.contract.Call(opts, &out, "investorCountry", _userAddress)

	if err != nil {
		return *new(uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint16)).(*uint16)

	return out0, err

}

// InvestorCountry is a free data retrieval call binding the contract method 0x7e42683b.
//
// Solidity: function investorCountry(address _userAddress) view returns(uint16)
func (_RWAIdentityRegistry *RWAIdentityRegistrySession) InvestorCountry(_userAddress common.Address) (uint16, error) {
	return _RWAIdentityRegistry.Contract.InvestorCountry(&_RWAIdentityRegistry.CallOpts, _userAddress)
}

// InvestorCountry is a free data retrieval call binding the contract method 0x7e42683b.
//
// Solidity: function investorCountry(address _userAddress) view returns(uint16)
func (_RWAIdentityRegistry *RWAIdentityRegistryCallerSession) InvestorCountry(_userAddress common.Address) (uint16, error) {
	return _RWAIdentityRegistry.Contract.InvestorCountry(&_RWAIdentityRegistry.CallOpts, _userAddress)
}

// IsAgent is a free data retrieval call binding the contract method 0x1ffbb064.
//
// Solidity: function isAgent(address _agent) view returns(bool)
func (_RWAIdentityRegistry *RWAIdentityRegistryCaller) IsAgent(opts *bind.CallOpts, _agent common.Address) (bool, error) {
	var out []interface{}
	err := _RWAIdentityRegistry.contract.Call(opts, &out, "isAgent", _agent)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsAgent is a free data retrieval call binding the contract method 0x1ffbb064.
//
// Solidity: function isAgent(address _agent) view returns(bool)
func (_RWAIdentityRegistry *RWAIdentityRegistrySession) IsAgent(_agent common.Address) (bool, error) {
	return _RWAIdentityRegistry.Contract.IsAgent(&_RWAIdentityRegistry.CallOpts, _agent)
}

// IsAgent is a free data retrieval call binding the contract method 0x1ffbb064.
//
// Solidity: function isAgent(address _agent) view returns(bool)
func (_RWAIdentityRegistry *RWAIdentityRegistryCallerSession) IsAgent(_agent common.Address) (bool, error) {
	return _RWAIdentityRegistry.Contract.IsAgent(&_RWAIdentityRegistry.CallOpts, _agent)
}

// IsUserVerified is a free data retrieval call binding the contract method 0xace417e0.
//
// Solidity: function isUserVerified(address _user) view returns(bool)
func (_RWAIdentityRegistry *RWAIdentityRegistryCaller) IsUserVerified(opts *bind.CallOpts, _user common.Address) (bool, error) {
	var out []interface{}
	err := _RWAIdentityRegistry.contract.Call(opts, &out, "isUserVerified", _user)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsUserVerified is a free data retrieval call binding the contract method 0xace417e0.
//
// Solidity: function isUserVerified(address _user) view returns(bool)
func (_RWAIdentityRegistry *RWAIdentityRegistrySession) IsUserVerified(_user common.Address) (bool, error) {
	return _RWAIdentityRegistry.Contract.IsUserVerified(&_RWAIdentityRegistry.CallOpts, _user)
}

// IsUserVerified is a free data retrieval call binding the contract method 0xace417e0.
//
// Solidity: function isUserVerified(address _user) view returns(bool)
func (_RWAIdentityRegistry *RWAIdentityRegistryCallerSession) IsUserVerified(_user common.Address) (bool, error) {
	return _RWAIdentityRegistry.Contract.IsUserVerified(&_RWAIdentityRegistry.CallOpts, _user)
}

// IsVerified is a free data retrieval call binding the contract method 0xb9209e33.
//
// Solidity: function isVerified(address _userAddress) view returns(bool)
func (_RWAIdentityRegistry *RWAIdentityRegistryCaller) IsVerified(opts *bind.CallOpts, _userAddress common.Address) (bool, error) {
	var out []interface{}
	err := _RWAIdentityRegistry.contract.Call(opts, &out, "isVerified", _userAddress)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsVerified is a free data retrieval call binding the contract method 0xb9209e33.
//
// Solidity: function isVerified(address _userAddress) view returns(bool)
func (_RWAIdentityRegistry *RWAIdentityRegistrySession) IsVerified(_userAddress common.Address) (bool, error) {
	return _RWAIdentityRegistry.Contract.IsVerified(&_RWAIdentityRegistry.CallOpts, _userAddress)
}

// IsVerified is a free data retrieval call binding the contract method 0xb9209e33.
//
// Solidity: function isVerified(address _userAddress) view returns(bool)
func (_RWAIdentityRegistry *RWAIdentityRegistryCallerSession) IsVerified(_userAddress common.Address) (bool, error) {
	return _RWAIdentityRegistry.Contract.IsVerified(&_RWAIdentityRegistry.CallOpts, _userAddress)
}

// IssuersRegistry is a free data retrieval call binding the contract method 0xb4f3fcb7.
//
// Solidity: function issuersRegistry() view returns(address)
func (_RWAIdentityRegistry *RWAIdentityRegistryCaller) IssuersRegistry(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RWAIdentityRegistry.contract.Call(opts, &out, "issuersRegistry")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// IssuersRegistry is a free data retrieval call binding the contract method 0xb4f3fcb7.
//
// Solidity: function issuersRegistry() view returns(address)
func (_RWAIdentityRegistry *RWAIdentityRegistrySession) IssuersRegistry() (common.Address, error) {
	return _RWAIdentityRegistry.Contract.IssuersRegistry(&_RWAIdentityRegistry.CallOpts)
}

// IssuersRegistry is a free data retrieval call binding the contract method 0xb4f3fcb7.
//
// Solidity: function issuersRegistry() view returns(address)
func (_RWAIdentityRegistry *RWAIdentityRegistryCallerSession) IssuersRegistry() (common.Address, error) {
	return _RWAIdentityRegistry.Contract.IssuersRegistry(&_RWAIdentityRegistry.CallOpts)
}

// KycManager is a free data retrieval call binding the contract method 0x7afea44f.
//
// Solidity: function kycManager() view returns(address)
func (_RWAIdentityRegistry *RWAIdentityRegistryCaller) KycManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RWAIdentityRegistry.contract.Call(opts, &out, "kycManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// KycManager is a free data retrieval call binding the contract method 0x7afea44f.
//
// Solidity: function kycManager() view returns(address)
func (_RWAIdentityRegistry *RWAIdentityRegistrySession) KycManager() (common.Address, error) {
	return _RWAIdentityRegistry.Contract.KycManager(&_RWAIdentityRegistry.CallOpts)
}

// KycManager is a free data retrieval call binding the contract method 0x7afea44f.
//
// Solidity: function kycManager() view returns(address)
func (_RWAIdentityRegistry *RWAIdentityRegistryCallerSession) KycManager() (common.Address, error) {
	return _RWAIdentityRegistry.Contract.KycManager(&_RWAIdentityRegistry.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_RWAIdentityRegistry *RWAIdentityRegistryCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RWAIdentityRegistry.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_RWAIdentityRegistry *RWAIdentityRegistrySession) Owner() (common.Address, error) {
	return _RWAIdentityRegistry.Contract.Owner(&_RWAIdentityRegistry.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_RWAIdentityRegistry *RWAIdentityRegistryCallerSession) Owner() (common.Address, error) {
	return _RWAIdentityRegistry.Contract.Owner(&_RWAIdentityRegistry.CallOpts)
}

// TopicsRegistry is a free data retrieval call binding the contract method 0x3b3e12f4.
//
// Solidity: function topicsRegistry() view returns(address)
func (_RWAIdentityRegistry *RWAIdentityRegistryCaller) TopicsRegistry(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RWAIdentityRegistry.contract.Call(opts, &out, "topicsRegistry")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// TopicsRegistry is a free data retrieval call binding the contract method 0x3b3e12f4.
//
// Solidity: function topicsRegistry() view returns(address)
func (_RWAIdentityRegistry *RWAIdentityRegistrySession) TopicsRegistry() (common.Address, error) {
	return _RWAIdentityRegistry.Contract.TopicsRegistry(&_RWAIdentityRegistry.CallOpts)
}

// TopicsRegistry is a free data retrieval call binding the contract method 0x3b3e12f4.
//
// Solidity: function topicsRegistry() view returns(address)
func (_RWAIdentityRegistry *RWAIdentityRegistryCallerSession) TopicsRegistry() (common.Address, error) {
	return _RWAIdentityRegistry.Contract.TopicsRegistry(&_RWAIdentityRegistry.CallOpts)
}

// UserCountry is a free data retrieval call binding the contract method 0xe8d7da1f.
//
// Solidity: function userCountry(address ) view returns(uint16)
func (_RWAIdentityRegistry *RWAIdentityRegistryCaller) UserCountry(opts *bind.CallOpts, arg0 common.Address) (uint16, error) {
	var out []interface{}
	err := _RWAIdentityRegistry.contract.Call(opts, &out, "userCountry", arg0)

	if err != nil {
		return *new(uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint16)).(*uint16)

	return out0, err

}

// UserCountry is a free data retrieval call binding the contract method 0xe8d7da1f.
//
// Solidity: function userCountry(address ) view returns(uint16)
func (_RWAIdentityRegistry *RWAIdentityRegistrySession) UserCountry(arg0 common.Address) (uint16, error) {
	return _RWAIdentityRegistry.Contract.UserCountry(&_RWAIdentityRegistry.CallOpts, arg0)
}

// UserCountry is a free data retrieval call binding the contract method 0xe8d7da1f.
//
// Solidity: function userCountry(address ) view returns(uint16)
func (_RWAIdentityRegistry *RWAIdentityRegistryCallerSession) UserCountry(arg0 common.Address) (uint16, error) {
	return _RWAIdentityRegistry.Contract.UserCountry(&_RWAIdentityRegistry.CallOpts, arg0)
}

// AddAgent is a paid mutator transaction binding the contract method 0x84e79842.
//
// Solidity: function addAgent(address _agent) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactor) AddAgent(opts *bind.TransactOpts, _agent common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.contract.Transact(opts, "addAgent", _agent)
}

// AddAgent is a paid mutator transaction binding the contract method 0x84e79842.
//
// Solidity: function addAgent(address _agent) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistrySession) AddAgent(_agent common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.AddAgent(&_RWAIdentityRegistry.TransactOpts, _agent)
}

// AddAgent is a paid mutator transaction binding the contract method 0x84e79842.
//
// Solidity: function addAgent(address _agent) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactorSession) AddAgent(_agent common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.AddAgent(&_RWAIdentityRegistry.TransactOpts, _agent)
}

// AddVerifiedUser is a paid mutator transaction binding the contract method 0x4836d586.
//
// Solidity: function addVerifiedUser(address _user, uint16 _country, bytes32 _identityHash, address _identity) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactor) AddVerifiedUser(opts *bind.TransactOpts, _user common.Address, _country uint16, _identityHash [32]byte, _identity common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.contract.Transact(opts, "addVerifiedUser", _user, _country, _identityHash, _identity)
}

// AddVerifiedUser is a paid mutator transaction binding the contract method 0x4836d586.
//
// Solidity: function addVerifiedUser(address _user, uint16 _country, bytes32 _identityHash, address _identity) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistrySession) AddVerifiedUser(_user common.Address, _country uint16, _identityHash [32]byte, _identity common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.AddVerifiedUser(&_RWAIdentityRegistry.TransactOpts, _user, _country, _identityHash, _identity)
}

// AddVerifiedUser is a paid mutator transaction binding the contract method 0x4836d586.
//
// Solidity: function addVerifiedUser(address _user, uint16 _country, bytes32 _identityHash, address _identity) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactorSession) AddVerifiedUser(_user common.Address, _country uint16, _identityHash [32]byte, _identity common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.AddVerifiedUser(&_RWAIdentityRegistry.TransactOpts, _user, _country, _identityHash, _identity)
}

// BatchRegisterIdentity is a paid mutator transaction binding the contract method 0x653dc9f1.
//
// Solidity: function batchRegisterIdentity(address[] _userAddresses, address[] _identities, uint16[] _countries) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactor) BatchRegisterIdentity(opts *bind.TransactOpts, _userAddresses []common.Address, _identities []common.Address, _countries []uint16) (*types.Transaction, error) {
	return _RWAIdentityRegistry.contract.Transact(opts, "batchRegisterIdentity", _userAddresses, _identities, _countries)
}

// BatchRegisterIdentity is a paid mutator transaction binding the contract method 0x653dc9f1.
//
// Solidity: function batchRegisterIdentity(address[] _userAddresses, address[] _identities, uint16[] _countries) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistrySession) BatchRegisterIdentity(_userAddresses []common.Address, _identities []common.Address, _countries []uint16) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.BatchRegisterIdentity(&_RWAIdentityRegistry.TransactOpts, _userAddresses, _identities, _countries)
}

// BatchRegisterIdentity is a paid mutator transaction binding the contract method 0x653dc9f1.
//
// Solidity: function batchRegisterIdentity(address[] _userAddresses, address[] _identities, uint16[] _countries) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactorSession) BatchRegisterIdentity(_userAddresses []common.Address, _identities []common.Address, _countries []uint16) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.BatchRegisterIdentity(&_RWAIdentityRegistry.TransactOpts, _userAddresses, _identities, _countries)
}

// DeleteIdentity is a paid mutator transaction binding the contract method 0xa8d29d1d.
//
// Solidity: function deleteIdentity(address _userAddress) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactor) DeleteIdentity(opts *bind.TransactOpts, _userAddress common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.contract.Transact(opts, "deleteIdentity", _userAddress)
}

// DeleteIdentity is a paid mutator transaction binding the contract method 0xa8d29d1d.
//
// Solidity: function deleteIdentity(address _userAddress) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistrySession) DeleteIdentity(_userAddress common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.DeleteIdentity(&_RWAIdentityRegistry.TransactOpts, _userAddress)
}

// DeleteIdentity is a paid mutator transaction binding the contract method 0xa8d29d1d.
//
// Solidity: function deleteIdentity(address _userAddress) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactorSession) DeleteIdentity(_userAddress common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.DeleteIdentity(&_RWAIdentityRegistry.TransactOpts, _userAddress)
}

// Init is a paid mutator transaction binding the contract method 0x184b9559.
//
// Solidity: function init(address _trustedIssuersRegistry, address _claimTopicsRegistry, address _identityStorage) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactor) Init(opts *bind.TransactOpts, _trustedIssuersRegistry common.Address, _claimTopicsRegistry common.Address, _identityStorage common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.contract.Transact(opts, "init", _trustedIssuersRegistry, _claimTopicsRegistry, _identityStorage)
}

// Init is a paid mutator transaction binding the contract method 0x184b9559.
//
// Solidity: function init(address _trustedIssuersRegistry, address _claimTopicsRegistry, address _identityStorage) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistrySession) Init(_trustedIssuersRegistry common.Address, _claimTopicsRegistry common.Address, _identityStorage common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.Init(&_RWAIdentityRegistry.TransactOpts, _trustedIssuersRegistry, _claimTopicsRegistry, _identityStorage)
}

// Init is a paid mutator transaction binding the contract method 0x184b9559.
//
// Solidity: function init(address _trustedIssuersRegistry, address _claimTopicsRegistry, address _identityStorage) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactorSession) Init(_trustedIssuersRegistry common.Address, _claimTopicsRegistry common.Address, _identityStorage common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.Init(&_RWAIdentityRegistry.TransactOpts, _trustedIssuersRegistry, _claimTopicsRegistry, _identityStorage)
}

// RegisterIdentity is a paid mutator transaction binding the contract method 0x454a03e0.
//
// Solidity: function registerIdentity(address _userAddress, address _identity, uint16 _country) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactor) RegisterIdentity(opts *bind.TransactOpts, _userAddress common.Address, _identity common.Address, _country uint16) (*types.Transaction, error) {
	return _RWAIdentityRegistry.contract.Transact(opts, "registerIdentity", _userAddress, _identity, _country)
}

// RegisterIdentity is a paid mutator transaction binding the contract method 0x454a03e0.
//
// Solidity: function registerIdentity(address _userAddress, address _identity, uint16 _country) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistrySession) RegisterIdentity(_userAddress common.Address, _identity common.Address, _country uint16) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.RegisterIdentity(&_RWAIdentityRegistry.TransactOpts, _userAddress, _identity, _country)
}

// RegisterIdentity is a paid mutator transaction binding the contract method 0x454a03e0.
//
// Solidity: function registerIdentity(address _userAddress, address _identity, uint16 _country) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactorSession) RegisterIdentity(_userAddress common.Address, _identity common.Address, _country uint16) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.RegisterIdentity(&_RWAIdentityRegistry.TransactOpts, _userAddress, _identity, _country)
}

// RemoveAgent is a paid mutator transaction binding the contract method 0x97a6278e.
//
// Solidity: function removeAgent(address _agent) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactor) RemoveAgent(opts *bind.TransactOpts, _agent common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.contract.Transact(opts, "removeAgent", _agent)
}

// RemoveAgent is a paid mutator transaction binding the contract method 0x97a6278e.
//
// Solidity: function removeAgent(address _agent) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistrySession) RemoveAgent(_agent common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.RemoveAgent(&_RWAIdentityRegistry.TransactOpts, _agent)
}

// RemoveAgent is a paid mutator transaction binding the contract method 0x97a6278e.
//
// Solidity: function removeAgent(address _agent) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactorSession) RemoveAgent(_agent common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.RemoveAgent(&_RWAIdentityRegistry.TransactOpts, _agent)
}

// RemoveVerifiedUser is a paid mutator transaction binding the contract method 0x25cb98d5.
//
// Solidity: function removeVerifiedUser(address _userAddress) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactor) RemoveVerifiedUser(opts *bind.TransactOpts, _userAddress common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.contract.Transact(opts, "removeVerifiedUser", _userAddress)
}

// RemoveVerifiedUser is a paid mutator transaction binding the contract method 0x25cb98d5.
//
// Solidity: function removeVerifiedUser(address _userAddress) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistrySession) RemoveVerifiedUser(_userAddress common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.RemoveVerifiedUser(&_RWAIdentityRegistry.TransactOpts, _userAddress)
}

// RemoveVerifiedUser is a paid mutator transaction binding the contract method 0x25cb98d5.
//
// Solidity: function removeVerifiedUser(address _userAddress) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactorSession) RemoveVerifiedUser(_userAddress common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.RemoveVerifiedUser(&_RWAIdentityRegistry.TransactOpts, _userAddress)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RWAIdentityRegistry.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_RWAIdentityRegistry *RWAIdentityRegistrySession) RenounceOwnership() (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.RenounceOwnership(&_RWAIdentityRegistry.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.RenounceOwnership(&_RWAIdentityRegistry.TransactOpts)
}

// SetClaimTopicsRegistry is a paid mutator transaction binding the contract method 0x670af6a9.
//
// Solidity: function setClaimTopicsRegistry(address _claimTopicsRegistry) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactor) SetClaimTopicsRegistry(opts *bind.TransactOpts, _claimTopicsRegistry common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.contract.Transact(opts, "setClaimTopicsRegistry", _claimTopicsRegistry)
}

// SetClaimTopicsRegistry is a paid mutator transaction binding the contract method 0x670af6a9.
//
// Solidity: function setClaimTopicsRegistry(address _claimTopicsRegistry) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistrySession) SetClaimTopicsRegistry(_claimTopicsRegistry common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.SetClaimTopicsRegistry(&_RWAIdentityRegistry.TransactOpts, _claimTopicsRegistry)
}

// SetClaimTopicsRegistry is a paid mutator transaction binding the contract method 0x670af6a9.
//
// Solidity: function setClaimTopicsRegistry(address _claimTopicsRegistry) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactorSession) SetClaimTopicsRegistry(_claimTopicsRegistry common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.SetClaimTopicsRegistry(&_RWAIdentityRegistry.TransactOpts, _claimTopicsRegistry)
}

// SetIdentityRegistryStorage is a paid mutator transaction binding the contract method 0x26d941ae.
//
// Solidity: function setIdentityRegistryStorage(address _identityRegistryStorage) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactor) SetIdentityRegistryStorage(opts *bind.TransactOpts, _identityRegistryStorage common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.contract.Transact(opts, "setIdentityRegistryStorage", _identityRegistryStorage)
}

// SetIdentityRegistryStorage is a paid mutator transaction binding the contract method 0x26d941ae.
//
// Solidity: function setIdentityRegistryStorage(address _identityRegistryStorage) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistrySession) SetIdentityRegistryStorage(_identityRegistryStorage common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.SetIdentityRegistryStorage(&_RWAIdentityRegistry.TransactOpts, _identityRegistryStorage)
}

// SetIdentityRegistryStorage is a paid mutator transaction binding the contract method 0x26d941ae.
//
// Solidity: function setIdentityRegistryStorage(address _identityRegistryStorage) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactorSession) SetIdentityRegistryStorage(_identityRegistryStorage common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.SetIdentityRegistryStorage(&_RWAIdentityRegistry.TransactOpts, _identityRegistryStorage)
}

// SetKYCManager is a paid mutator transaction binding the contract method 0x37e05590.
//
// Solidity: function setKYCManager(address _kycManager) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactor) SetKYCManager(opts *bind.TransactOpts, _kycManager common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.contract.Transact(opts, "setKYCManager", _kycManager)
}

// SetKYCManager is a paid mutator transaction binding the contract method 0x37e05590.
//
// Solidity: function setKYCManager(address _kycManager) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistrySession) SetKYCManager(_kycManager common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.SetKYCManager(&_RWAIdentityRegistry.TransactOpts, _kycManager)
}

// SetKYCManager is a paid mutator transaction binding the contract method 0x37e05590.
//
// Solidity: function setKYCManager(address _kycManager) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactorSession) SetKYCManager(_kycManager common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.SetKYCManager(&_RWAIdentityRegistry.TransactOpts, _kycManager)
}

// SetTrustedIssuersRegistry is a paid mutator transaction binding the contract method 0xe744d789.
//
// Solidity: function setTrustedIssuersRegistry(address _trustedIssuersRegistry) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactor) SetTrustedIssuersRegistry(opts *bind.TransactOpts, _trustedIssuersRegistry common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.contract.Transact(opts, "setTrustedIssuersRegistry", _trustedIssuersRegistry)
}

// SetTrustedIssuersRegistry is a paid mutator transaction binding the contract method 0xe744d789.
//
// Solidity: function setTrustedIssuersRegistry(address _trustedIssuersRegistry) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistrySession) SetTrustedIssuersRegistry(_trustedIssuersRegistry common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.SetTrustedIssuersRegistry(&_RWAIdentityRegistry.TransactOpts, _trustedIssuersRegistry)
}

// SetTrustedIssuersRegistry is a paid mutator transaction binding the contract method 0xe744d789.
//
// Solidity: function setTrustedIssuersRegistry(address _trustedIssuersRegistry) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactorSession) SetTrustedIssuersRegistry(_trustedIssuersRegistry common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.SetTrustedIssuersRegistry(&_RWAIdentityRegistry.TransactOpts, _trustedIssuersRegistry)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistrySession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.TransferOwnership(&_RWAIdentityRegistry.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.TransferOwnership(&_RWAIdentityRegistry.TransactOpts, newOwner)
}

// UpdateCountry is a paid mutator transaction binding the contract method 0x3b239a7f.
//
// Solidity: function updateCountry(address _userAddress, uint16 _country) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactor) UpdateCountry(opts *bind.TransactOpts, _userAddress common.Address, _country uint16) (*types.Transaction, error) {
	return _RWAIdentityRegistry.contract.Transact(opts, "updateCountry", _userAddress, _country)
}

// UpdateCountry is a paid mutator transaction binding the contract method 0x3b239a7f.
//
// Solidity: function updateCountry(address _userAddress, uint16 _country) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistrySession) UpdateCountry(_userAddress common.Address, _country uint16) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.UpdateCountry(&_RWAIdentityRegistry.TransactOpts, _userAddress, _country)
}

// UpdateCountry is a paid mutator transaction binding the contract method 0x3b239a7f.
//
// Solidity: function updateCountry(address _userAddress, uint16 _country) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactorSession) UpdateCountry(_userAddress common.Address, _country uint16) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.UpdateCountry(&_RWAIdentityRegistry.TransactOpts, _userAddress, _country)
}

// UpdateIdentity is a paid mutator transaction binding the contract method 0x8e098ca1.
//
// Solidity: function updateIdentity(address _userAddress, address _identity) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactor) UpdateIdentity(opts *bind.TransactOpts, _userAddress common.Address, _identity common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.contract.Transact(opts, "updateIdentity", _userAddress, _identity)
}

// UpdateIdentity is a paid mutator transaction binding the contract method 0x8e098ca1.
//
// Solidity: function updateIdentity(address _userAddress, address _identity) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistrySession) UpdateIdentity(_userAddress common.Address, _identity common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.UpdateIdentity(&_RWAIdentityRegistry.TransactOpts, _userAddress, _identity)
}

// UpdateIdentity is a paid mutator transaction binding the contract method 0x8e098ca1.
//
// Solidity: function updateIdentity(address _userAddress, address _identity) returns()
func (_RWAIdentityRegistry *RWAIdentityRegistryTransactorSession) UpdateIdentity(_userAddress common.Address, _identity common.Address) (*types.Transaction, error) {
	return _RWAIdentityRegistry.Contract.UpdateIdentity(&_RWAIdentityRegistry.TransactOpts, _userAddress, _identity)
}

// RWAIdentityRegistryAgentAddedIterator is returned from FilterAgentAdded and is used to iterate over the raw logs and unpacked data for AgentAdded events raised by the RWAIdentityRegistry contract.
type RWAIdentityRegistryAgentAddedIterator struct {
	Event *RWAIdentityRegistryAgentAdded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RWAIdentityRegistryAgentAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RWAIdentityRegistryAgentAdded)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RWAIdentityRegistryAgentAdded)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RWAIdentityRegistryAgentAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RWAIdentityRegistryAgentAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RWAIdentityRegistryAgentAdded represents a AgentAdded event raised by the RWAIdentityRegistry contract.
type RWAIdentityRegistryAgentAdded struct {
	Agent common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterAgentAdded is a free log retrieval operation binding the contract event 0xf68e73cec97f2d70aa641fb26e87a4383686e2efacb648f2165aeb02ac562ec5.
//
// Solidity: event AgentAdded(address indexed _agent)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) FilterAgentAdded(opts *bind.FilterOpts, _agent []common.Address) (*RWAIdentityRegistryAgentAddedIterator, error) {

	var _agentRule []interface{}
	for _, _agentItem := range _agent {
		_agentRule = append(_agentRule, _agentItem)
	}

	logs, sub, err := _RWAIdentityRegistry.contract.FilterLogs(opts, "AgentAdded", _agentRule)
	if err != nil {
		return nil, err
	}
	return &RWAIdentityRegistryAgentAddedIterator{contract: _RWAIdentityRegistry.contract, event: "AgentAdded", logs: logs, sub: sub}, nil
}

// WatchAgentAdded is a free log subscription operation binding the contract event 0xf68e73cec97f2d70aa641fb26e87a4383686e2efacb648f2165aeb02ac562ec5.
//
// Solidity: event AgentAdded(address indexed _agent)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) WatchAgentAdded(opts *bind.WatchOpts, sink chan<- *RWAIdentityRegistryAgentAdded, _agent []common.Address) (event.Subscription, error) {

	var _agentRule []interface{}
	for _, _agentItem := range _agent {
		_agentRule = append(_agentRule, _agentItem)
	}

	logs, sub, err := _RWAIdentityRegistry.contract.WatchLogs(opts, "AgentAdded", _agentRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RWAIdentityRegistryAgentAdded)
				if err := _RWAIdentityRegistry.contract.UnpackLog(event, "AgentAdded", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAgentAdded is a log parse operation binding the contract event 0xf68e73cec97f2d70aa641fb26e87a4383686e2efacb648f2165aeb02ac562ec5.
//
// Solidity: event AgentAdded(address indexed _agent)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) ParseAgentAdded(log types.Log) (*RWAIdentityRegistryAgentAdded, error) {
	event := new(RWAIdentityRegistryAgentAdded)
	if err := _RWAIdentityRegistry.contract.UnpackLog(event, "AgentAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RWAIdentityRegistryAgentRemovedIterator is returned from FilterAgentRemoved and is used to iterate over the raw logs and unpacked data for AgentRemoved events raised by the RWAIdentityRegistry contract.
type RWAIdentityRegistryAgentRemovedIterator struct {
	Event *RWAIdentityRegistryAgentRemoved // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RWAIdentityRegistryAgentRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RWAIdentityRegistryAgentRemoved)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RWAIdentityRegistryAgentRemoved)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RWAIdentityRegistryAgentRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RWAIdentityRegistryAgentRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RWAIdentityRegistryAgentRemoved represents a AgentRemoved event raised by the RWAIdentityRegistry contract.
type RWAIdentityRegistryAgentRemoved struct {
	Agent common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterAgentRemoved is a free log retrieval operation binding the contract event 0xed9c8ad8d5a0a66898ea49d2956929c93ae2e8bd50281b2ed897c5d1a6737e0b.
//
// Solidity: event AgentRemoved(address indexed _agent)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) FilterAgentRemoved(opts *bind.FilterOpts, _agent []common.Address) (*RWAIdentityRegistryAgentRemovedIterator, error) {

	var _agentRule []interface{}
	for _, _agentItem := range _agent {
		_agentRule = append(_agentRule, _agentItem)
	}

	logs, sub, err := _RWAIdentityRegistry.contract.FilterLogs(opts, "AgentRemoved", _agentRule)
	if err != nil {
		return nil, err
	}
	return &RWAIdentityRegistryAgentRemovedIterator{contract: _RWAIdentityRegistry.contract, event: "AgentRemoved", logs: logs, sub: sub}, nil
}

// WatchAgentRemoved is a free log subscription operation binding the contract event 0xed9c8ad8d5a0a66898ea49d2956929c93ae2e8bd50281b2ed897c5d1a6737e0b.
//
// Solidity: event AgentRemoved(address indexed _agent)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) WatchAgentRemoved(opts *bind.WatchOpts, sink chan<- *RWAIdentityRegistryAgentRemoved, _agent []common.Address) (event.Subscription, error) {

	var _agentRule []interface{}
	for _, _agentItem := range _agent {
		_agentRule = append(_agentRule, _agentItem)
	}

	logs, sub, err := _RWAIdentityRegistry.contract.WatchLogs(opts, "AgentRemoved", _agentRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RWAIdentityRegistryAgentRemoved)
				if err := _RWAIdentityRegistry.contract.UnpackLog(event, "AgentRemoved", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAgentRemoved is a log parse operation binding the contract event 0xed9c8ad8d5a0a66898ea49d2956929c93ae2e8bd50281b2ed897c5d1a6737e0b.
//
// Solidity: event AgentRemoved(address indexed _agent)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) ParseAgentRemoved(log types.Log) (*RWAIdentityRegistryAgentRemoved, error) {
	event := new(RWAIdentityRegistryAgentRemoved)
	if err := _RWAIdentityRegistry.contract.UnpackLog(event, "AgentRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RWAIdentityRegistryClaimTopicsRegistrySetIterator is returned from FilterClaimTopicsRegistrySet and is used to iterate over the raw logs and unpacked data for ClaimTopicsRegistrySet events raised by the RWAIdentityRegistry contract.
type RWAIdentityRegistryClaimTopicsRegistrySetIterator struct {
	Event *RWAIdentityRegistryClaimTopicsRegistrySet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RWAIdentityRegistryClaimTopicsRegistrySetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RWAIdentityRegistryClaimTopicsRegistrySet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RWAIdentityRegistryClaimTopicsRegistrySet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RWAIdentityRegistryClaimTopicsRegistrySetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RWAIdentityRegistryClaimTopicsRegistrySetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RWAIdentityRegistryClaimTopicsRegistrySet represents a ClaimTopicsRegistrySet event raised by the RWAIdentityRegistry contract.
type RWAIdentityRegistryClaimTopicsRegistrySet struct {
	ClaimTopicsRegistry common.Address
	Raw                 types.Log // Blockchain specific contextual infos
}

// FilterClaimTopicsRegistrySet is a free log retrieval operation binding the contract event 0x7170bf15b246e880b2369cd7c67d057760d8a35149e8c64dde91efa22bcc76d0.
//
// Solidity: event ClaimTopicsRegistrySet(address indexed claimTopicsRegistry)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) FilterClaimTopicsRegistrySet(opts *bind.FilterOpts, claimTopicsRegistry []common.Address) (*RWAIdentityRegistryClaimTopicsRegistrySetIterator, error) {

	var claimTopicsRegistryRule []interface{}
	for _, claimTopicsRegistryItem := range claimTopicsRegistry {
		claimTopicsRegistryRule = append(claimTopicsRegistryRule, claimTopicsRegistryItem)
	}

	logs, sub, err := _RWAIdentityRegistry.contract.FilterLogs(opts, "ClaimTopicsRegistrySet", claimTopicsRegistryRule)
	if err != nil {
		return nil, err
	}
	return &RWAIdentityRegistryClaimTopicsRegistrySetIterator{contract: _RWAIdentityRegistry.contract, event: "ClaimTopicsRegistrySet", logs: logs, sub: sub}, nil
}

// WatchClaimTopicsRegistrySet is a free log subscription operation binding the contract event 0x7170bf15b246e880b2369cd7c67d057760d8a35149e8c64dde91efa22bcc76d0.
//
// Solidity: event ClaimTopicsRegistrySet(address indexed claimTopicsRegistry)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) WatchClaimTopicsRegistrySet(opts *bind.WatchOpts, sink chan<- *RWAIdentityRegistryClaimTopicsRegistrySet, claimTopicsRegistry []common.Address) (event.Subscription, error) {

	var claimTopicsRegistryRule []interface{}
	for _, claimTopicsRegistryItem := range claimTopicsRegistry {
		claimTopicsRegistryRule = append(claimTopicsRegistryRule, claimTopicsRegistryItem)
	}

	logs, sub, err := _RWAIdentityRegistry.contract.WatchLogs(opts, "ClaimTopicsRegistrySet", claimTopicsRegistryRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RWAIdentityRegistryClaimTopicsRegistrySet)
				if err := _RWAIdentityRegistry.contract.UnpackLog(event, "ClaimTopicsRegistrySet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseClaimTopicsRegistrySet is a log parse operation binding the contract event 0x7170bf15b246e880b2369cd7c67d057760d8a35149e8c64dde91efa22bcc76d0.
//
// Solidity: event ClaimTopicsRegistrySet(address indexed claimTopicsRegistry)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) ParseClaimTopicsRegistrySet(log types.Log) (*RWAIdentityRegistryClaimTopicsRegistrySet, error) {
	event := new(RWAIdentityRegistryClaimTopicsRegistrySet)
	if err := _RWAIdentityRegistry.contract.UnpackLog(event, "ClaimTopicsRegistrySet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RWAIdentityRegistryCountryUpdatedIterator is returned from FilterCountryUpdated and is used to iterate over the raw logs and unpacked data for CountryUpdated events raised by the RWAIdentityRegistry contract.
type RWAIdentityRegistryCountryUpdatedIterator struct {
	Event *RWAIdentityRegistryCountryUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RWAIdentityRegistryCountryUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RWAIdentityRegistryCountryUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RWAIdentityRegistryCountryUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RWAIdentityRegistryCountryUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RWAIdentityRegistryCountryUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RWAIdentityRegistryCountryUpdated represents a CountryUpdated event raised by the RWAIdentityRegistry contract.
type RWAIdentityRegistryCountryUpdated struct {
	InvestorAddress common.Address
	Country         uint16
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterCountryUpdated is a free log retrieval operation binding the contract event 0x04ed3b726495c2dca1ff1215d9ca54e1a4030abb5e82b0f6ce55702416cee853.
//
// Solidity: event CountryUpdated(address indexed investorAddress, uint16 indexed country)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) FilterCountryUpdated(opts *bind.FilterOpts, investorAddress []common.Address, country []uint16) (*RWAIdentityRegistryCountryUpdatedIterator, error) {

	var investorAddressRule []interface{}
	for _, investorAddressItem := range investorAddress {
		investorAddressRule = append(investorAddressRule, investorAddressItem)
	}
	var countryRule []interface{}
	for _, countryItem := range country {
		countryRule = append(countryRule, countryItem)
	}

	logs, sub, err := _RWAIdentityRegistry.contract.FilterLogs(opts, "CountryUpdated", investorAddressRule, countryRule)
	if err != nil {
		return nil, err
	}
	return &RWAIdentityRegistryCountryUpdatedIterator{contract: _RWAIdentityRegistry.contract, event: "CountryUpdated", logs: logs, sub: sub}, nil
}

// WatchCountryUpdated is a free log subscription operation binding the contract event 0x04ed3b726495c2dca1ff1215d9ca54e1a4030abb5e82b0f6ce55702416cee853.
//
// Solidity: event CountryUpdated(address indexed investorAddress, uint16 indexed country)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) WatchCountryUpdated(opts *bind.WatchOpts, sink chan<- *RWAIdentityRegistryCountryUpdated, investorAddress []common.Address, country []uint16) (event.Subscription, error) {

	var investorAddressRule []interface{}
	for _, investorAddressItem := range investorAddress {
		investorAddressRule = append(investorAddressRule, investorAddressItem)
	}
	var countryRule []interface{}
	for _, countryItem := range country {
		countryRule = append(countryRule, countryItem)
	}

	logs, sub, err := _RWAIdentityRegistry.contract.WatchLogs(opts, "CountryUpdated", investorAddressRule, countryRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RWAIdentityRegistryCountryUpdated)
				if err := _RWAIdentityRegistry.contract.UnpackLog(event, "CountryUpdated", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseCountryUpdated is a log parse operation binding the contract event 0x04ed3b726495c2dca1ff1215d9ca54e1a4030abb5e82b0f6ce55702416cee853.
//
// Solidity: event CountryUpdated(address indexed investorAddress, uint16 indexed country)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) ParseCountryUpdated(log types.Log) (*RWAIdentityRegistryCountryUpdated, error) {
	event := new(RWAIdentityRegistryCountryUpdated)
	if err := _RWAIdentityRegistry.contract.UnpackLog(event, "CountryUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RWAIdentityRegistryIdentityRegisteredIterator is returned from FilterIdentityRegistered and is used to iterate over the raw logs and unpacked data for IdentityRegistered events raised by the RWAIdentityRegistry contract.
type RWAIdentityRegistryIdentityRegisteredIterator struct {
	Event *RWAIdentityRegistryIdentityRegistered // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RWAIdentityRegistryIdentityRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RWAIdentityRegistryIdentityRegistered)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RWAIdentityRegistryIdentityRegistered)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RWAIdentityRegistryIdentityRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RWAIdentityRegistryIdentityRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RWAIdentityRegistryIdentityRegistered represents a IdentityRegistered event raised by the RWAIdentityRegistry contract.
type RWAIdentityRegistryIdentityRegistered struct {
	InvestorAddress common.Address
	Identity        common.Address
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterIdentityRegistered is a free log retrieval operation binding the contract event 0x6ae73635c50d24a45af6fbd5e016ac4bed179addbc8bf24e04ff0fcc6d33af19.
//
// Solidity: event IdentityRegistered(address indexed investorAddress, address indexed identity)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) FilterIdentityRegistered(opts *bind.FilterOpts, investorAddress []common.Address, identity []common.Address) (*RWAIdentityRegistryIdentityRegisteredIterator, error) {

	var investorAddressRule []interface{}
	for _, investorAddressItem := range investorAddress {
		investorAddressRule = append(investorAddressRule, investorAddressItem)
	}
	var identityRule []interface{}
	for _, identityItem := range identity {
		identityRule = append(identityRule, identityItem)
	}

	logs, sub, err := _RWAIdentityRegistry.contract.FilterLogs(opts, "IdentityRegistered", investorAddressRule, identityRule)
	if err != nil {
		return nil, err
	}
	return &RWAIdentityRegistryIdentityRegisteredIterator{contract: _RWAIdentityRegistry.contract, event: "IdentityRegistered", logs: logs, sub: sub}, nil
}

// WatchIdentityRegistered is a free log subscription operation binding the contract event 0x6ae73635c50d24a45af6fbd5e016ac4bed179addbc8bf24e04ff0fcc6d33af19.
//
// Solidity: event IdentityRegistered(address indexed investorAddress, address indexed identity)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) WatchIdentityRegistered(opts *bind.WatchOpts, sink chan<- *RWAIdentityRegistryIdentityRegistered, investorAddress []common.Address, identity []common.Address) (event.Subscription, error) {

	var investorAddressRule []interface{}
	for _, investorAddressItem := range investorAddress {
		investorAddressRule = append(investorAddressRule, investorAddressItem)
	}
	var identityRule []interface{}
	for _, identityItem := range identity {
		identityRule = append(identityRule, identityItem)
	}

	logs, sub, err := _RWAIdentityRegistry.contract.WatchLogs(opts, "IdentityRegistered", investorAddressRule, identityRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RWAIdentityRegistryIdentityRegistered)
				if err := _RWAIdentityRegistry.contract.UnpackLog(event, "IdentityRegistered", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseIdentityRegistered is a log parse operation binding the contract event 0x6ae73635c50d24a45af6fbd5e016ac4bed179addbc8bf24e04ff0fcc6d33af19.
//
// Solidity: event IdentityRegistered(address indexed investorAddress, address indexed identity)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) ParseIdentityRegistered(log types.Log) (*RWAIdentityRegistryIdentityRegistered, error) {
	event := new(RWAIdentityRegistryIdentityRegistered)
	if err := _RWAIdentityRegistry.contract.UnpackLog(event, "IdentityRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RWAIdentityRegistryIdentityRemovedIterator is returned from FilterIdentityRemoved and is used to iterate over the raw logs and unpacked data for IdentityRemoved events raised by the RWAIdentityRegistry contract.
type RWAIdentityRegistryIdentityRemovedIterator struct {
	Event *RWAIdentityRegistryIdentityRemoved // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RWAIdentityRegistryIdentityRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RWAIdentityRegistryIdentityRemoved)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RWAIdentityRegistryIdentityRemoved)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RWAIdentityRegistryIdentityRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RWAIdentityRegistryIdentityRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RWAIdentityRegistryIdentityRemoved represents a IdentityRemoved event raised by the RWAIdentityRegistry contract.
type RWAIdentityRegistryIdentityRemoved struct {
	InvestorAddress common.Address
	Identity        common.Address
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterIdentityRemoved is a free log retrieval operation binding the contract event 0x59d6590e225b81befe259af056324092801080acbb7feab310eb34678871f327.
//
// Solidity: event IdentityRemoved(address indexed investorAddress, address indexed identity)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) FilterIdentityRemoved(opts *bind.FilterOpts, investorAddress []common.Address, identity []common.Address) (*RWAIdentityRegistryIdentityRemovedIterator, error) {

	var investorAddressRule []interface{}
	for _, investorAddressItem := range investorAddress {
		investorAddressRule = append(investorAddressRule, investorAddressItem)
	}
	var identityRule []interface{}
	for _, identityItem := range identity {
		identityRule = append(identityRule, identityItem)
	}

	logs, sub, err := _RWAIdentityRegistry.contract.FilterLogs(opts, "IdentityRemoved", investorAddressRule, identityRule)
	if err != nil {
		return nil, err
	}
	return &RWAIdentityRegistryIdentityRemovedIterator{contract: _RWAIdentityRegistry.contract, event: "IdentityRemoved", logs: logs, sub: sub}, nil
}

// WatchIdentityRemoved is a free log subscription operation binding the contract event 0x59d6590e225b81befe259af056324092801080acbb7feab310eb34678871f327.
//
// Solidity: event IdentityRemoved(address indexed investorAddress, address indexed identity)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) WatchIdentityRemoved(opts *bind.WatchOpts, sink chan<- *RWAIdentityRegistryIdentityRemoved, investorAddress []common.Address, identity []common.Address) (event.Subscription, error) {

	var investorAddressRule []interface{}
	for _, investorAddressItem := range investorAddress {
		investorAddressRule = append(investorAddressRule, investorAddressItem)
	}
	var identityRule []interface{}
	for _, identityItem := range identity {
		identityRule = append(identityRule, identityItem)
	}

	logs, sub, err := _RWAIdentityRegistry.contract.WatchLogs(opts, "IdentityRemoved", investorAddressRule, identityRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RWAIdentityRegistryIdentityRemoved)
				if err := _RWAIdentityRegistry.contract.UnpackLog(event, "IdentityRemoved", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseIdentityRemoved is a log parse operation binding the contract event 0x59d6590e225b81befe259af056324092801080acbb7feab310eb34678871f327.
//
// Solidity: event IdentityRemoved(address indexed investorAddress, address indexed identity)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) ParseIdentityRemoved(log types.Log) (*RWAIdentityRegistryIdentityRemoved, error) {
	event := new(RWAIdentityRegistryIdentityRemoved)
	if err := _RWAIdentityRegistry.contract.UnpackLog(event, "IdentityRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RWAIdentityRegistryIdentityStorageSetIterator is returned from FilterIdentityStorageSet and is used to iterate over the raw logs and unpacked data for IdentityStorageSet events raised by the RWAIdentityRegistry contract.
type RWAIdentityRegistryIdentityStorageSetIterator struct {
	Event *RWAIdentityRegistryIdentityStorageSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RWAIdentityRegistryIdentityStorageSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RWAIdentityRegistryIdentityStorageSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RWAIdentityRegistryIdentityStorageSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RWAIdentityRegistryIdentityStorageSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RWAIdentityRegistryIdentityStorageSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RWAIdentityRegistryIdentityStorageSet represents a IdentityStorageSet event raised by the RWAIdentityRegistry contract.
type RWAIdentityRegistryIdentityStorageSet struct {
	IdentityStorage common.Address
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterIdentityStorageSet is a free log retrieval operation binding the contract event 0x2fa8b95c1db7afe99e3398f3792f008135cedc1fa26b0bb2ecd2352cd166d53c.
//
// Solidity: event IdentityStorageSet(address indexed identityStorage)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) FilterIdentityStorageSet(opts *bind.FilterOpts, identityStorage []common.Address) (*RWAIdentityRegistryIdentityStorageSetIterator, error) {

	var identityStorageRule []interface{}
	for _, identityStorageItem := range identityStorage {
		identityStorageRule = append(identityStorageRule, identityStorageItem)
	}

	logs, sub, err := _RWAIdentityRegistry.contract.FilterLogs(opts, "IdentityStorageSet", identityStorageRule)
	if err != nil {
		return nil, err
	}
	return &RWAIdentityRegistryIdentityStorageSetIterator{contract: _RWAIdentityRegistry.contract, event: "IdentityStorageSet", logs: logs, sub: sub}, nil
}

// WatchIdentityStorageSet is a free log subscription operation binding the contract event 0x2fa8b95c1db7afe99e3398f3792f008135cedc1fa26b0bb2ecd2352cd166d53c.
//
// Solidity: event IdentityStorageSet(address indexed identityStorage)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) WatchIdentityStorageSet(opts *bind.WatchOpts, sink chan<- *RWAIdentityRegistryIdentityStorageSet, identityStorage []common.Address) (event.Subscription, error) {

	var identityStorageRule []interface{}
	for _, identityStorageItem := range identityStorage {
		identityStorageRule = append(identityStorageRule, identityStorageItem)
	}

	logs, sub, err := _RWAIdentityRegistry.contract.WatchLogs(opts, "IdentityStorageSet", identityStorageRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RWAIdentityRegistryIdentityStorageSet)
				if err := _RWAIdentityRegistry.contract.UnpackLog(event, "IdentityStorageSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseIdentityStorageSet is a log parse operation binding the contract event 0x2fa8b95c1db7afe99e3398f3792f008135cedc1fa26b0bb2ecd2352cd166d53c.
//
// Solidity: event IdentityStorageSet(address indexed identityStorage)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) ParseIdentityStorageSet(log types.Log) (*RWAIdentityRegistryIdentityStorageSet, error) {
	event := new(RWAIdentityRegistryIdentityStorageSet)
	if err := _RWAIdentityRegistry.contract.UnpackLog(event, "IdentityStorageSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RWAIdentityRegistryIdentityUpdatedIterator is returned from FilterIdentityUpdated and is used to iterate over the raw logs and unpacked data for IdentityUpdated events raised by the RWAIdentityRegistry contract.
type RWAIdentityRegistryIdentityUpdatedIterator struct {
	Event *RWAIdentityRegistryIdentityUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RWAIdentityRegistryIdentityUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RWAIdentityRegistryIdentityUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RWAIdentityRegistryIdentityUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RWAIdentityRegistryIdentityUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RWAIdentityRegistryIdentityUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RWAIdentityRegistryIdentityUpdated represents a IdentityUpdated event raised by the RWAIdentityRegistry contract.
type RWAIdentityRegistryIdentityUpdated struct {
	OldIdentity common.Address
	NewIdentity common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterIdentityUpdated is a free log retrieval operation binding the contract event 0xe98082932c8056a0f514da9104e4a66bc2cbaef102ad59d90c4b24220ebf6010.
//
// Solidity: event IdentityUpdated(address indexed oldIdentity, address indexed newIdentity)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) FilterIdentityUpdated(opts *bind.FilterOpts, oldIdentity []common.Address, newIdentity []common.Address) (*RWAIdentityRegistryIdentityUpdatedIterator, error) {

	var oldIdentityRule []interface{}
	for _, oldIdentityItem := range oldIdentity {
		oldIdentityRule = append(oldIdentityRule, oldIdentityItem)
	}
	var newIdentityRule []interface{}
	for _, newIdentityItem := range newIdentity {
		newIdentityRule = append(newIdentityRule, newIdentityItem)
	}

	logs, sub, err := _RWAIdentityRegistry.contract.FilterLogs(opts, "IdentityUpdated", oldIdentityRule, newIdentityRule)
	if err != nil {
		return nil, err
	}
	return &RWAIdentityRegistryIdentityUpdatedIterator{contract: _RWAIdentityRegistry.contract, event: "IdentityUpdated", logs: logs, sub: sub}, nil
}

// WatchIdentityUpdated is a free log subscription operation binding the contract event 0xe98082932c8056a0f514da9104e4a66bc2cbaef102ad59d90c4b24220ebf6010.
//
// Solidity: event IdentityUpdated(address indexed oldIdentity, address indexed newIdentity)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) WatchIdentityUpdated(opts *bind.WatchOpts, sink chan<- *RWAIdentityRegistryIdentityUpdated, oldIdentity []common.Address, newIdentity []common.Address) (event.Subscription, error) {

	var oldIdentityRule []interface{}
	for _, oldIdentityItem := range oldIdentity {
		oldIdentityRule = append(oldIdentityRule, oldIdentityItem)
	}
	var newIdentityRule []interface{}
	for _, newIdentityItem := range newIdentity {
		newIdentityRule = append(newIdentityRule, newIdentityItem)
	}

	logs, sub, err := _RWAIdentityRegistry.contract.WatchLogs(opts, "IdentityUpdated", oldIdentityRule, newIdentityRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RWAIdentityRegistryIdentityUpdated)
				if err := _RWAIdentityRegistry.contract.UnpackLog(event, "IdentityUpdated", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseIdentityUpdated is a log parse operation binding the contract event 0xe98082932c8056a0f514da9104e4a66bc2cbaef102ad59d90c4b24220ebf6010.
//
// Solidity: event IdentityUpdated(address indexed oldIdentity, address indexed newIdentity)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) ParseIdentityUpdated(log types.Log) (*RWAIdentityRegistryIdentityUpdated, error) {
	event := new(RWAIdentityRegistryIdentityUpdated)
	if err := _RWAIdentityRegistry.contract.UnpackLog(event, "IdentityUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RWAIdentityRegistryInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the RWAIdentityRegistry contract.
type RWAIdentityRegistryInitializedIterator struct {
	Event *RWAIdentityRegistryInitialized // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RWAIdentityRegistryInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RWAIdentityRegistryInitialized)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RWAIdentityRegistryInitialized)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RWAIdentityRegistryInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RWAIdentityRegistryInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RWAIdentityRegistryInitialized represents a Initialized event raised by the RWAIdentityRegistry contract.
type RWAIdentityRegistryInitialized struct {
	Version uint8
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) FilterInitialized(opts *bind.FilterOpts) (*RWAIdentityRegistryInitializedIterator, error) {

	logs, sub, err := _RWAIdentityRegistry.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &RWAIdentityRegistryInitializedIterator{contract: _RWAIdentityRegistry.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *RWAIdentityRegistryInitialized) (event.Subscription, error) {

	logs, sub, err := _RWAIdentityRegistry.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RWAIdentityRegistryInitialized)
				if err := _RWAIdentityRegistry.contract.UnpackLog(event, "Initialized", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseInitialized is a log parse operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) ParseInitialized(log types.Log) (*RWAIdentityRegistryInitialized, error) {
	event := new(RWAIdentityRegistryInitialized)
	if err := _RWAIdentityRegistry.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RWAIdentityRegistryKYCManagerUpdatedIterator is returned from FilterKYCManagerUpdated and is used to iterate over the raw logs and unpacked data for KYCManagerUpdated events raised by the RWAIdentityRegistry contract.
type RWAIdentityRegistryKYCManagerUpdatedIterator struct {
	Event *RWAIdentityRegistryKYCManagerUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RWAIdentityRegistryKYCManagerUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RWAIdentityRegistryKYCManagerUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RWAIdentityRegistryKYCManagerUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RWAIdentityRegistryKYCManagerUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RWAIdentityRegistryKYCManagerUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RWAIdentityRegistryKYCManagerUpdated represents a KYCManagerUpdated event raised by the RWAIdentityRegistry contract.
type RWAIdentityRegistryKYCManagerUpdated struct {
	OldManager common.Address
	NewManager common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterKYCManagerUpdated is a free log retrieval operation binding the contract event 0x9412ed1ce06b5194d9706839faa4eda1a46d8a47ce88d53d09076dc450c26c64.
//
// Solidity: event KYCManagerUpdated(address indexed oldManager, address indexed newManager)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) FilterKYCManagerUpdated(opts *bind.FilterOpts, oldManager []common.Address, newManager []common.Address) (*RWAIdentityRegistryKYCManagerUpdatedIterator, error) {

	var oldManagerRule []interface{}
	for _, oldManagerItem := range oldManager {
		oldManagerRule = append(oldManagerRule, oldManagerItem)
	}
	var newManagerRule []interface{}
	for _, newManagerItem := range newManager {
		newManagerRule = append(newManagerRule, newManagerItem)
	}

	logs, sub, err := _RWAIdentityRegistry.contract.FilterLogs(opts, "KYCManagerUpdated", oldManagerRule, newManagerRule)
	if err != nil {
		return nil, err
	}
	return &RWAIdentityRegistryKYCManagerUpdatedIterator{contract: _RWAIdentityRegistry.contract, event: "KYCManagerUpdated", logs: logs, sub: sub}, nil
}

// WatchKYCManagerUpdated is a free log subscription operation binding the contract event 0x9412ed1ce06b5194d9706839faa4eda1a46d8a47ce88d53d09076dc450c26c64.
//
// Solidity: event KYCManagerUpdated(address indexed oldManager, address indexed newManager)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) WatchKYCManagerUpdated(opts *bind.WatchOpts, sink chan<- *RWAIdentityRegistryKYCManagerUpdated, oldManager []common.Address, newManager []common.Address) (event.Subscription, error) {

	var oldManagerRule []interface{}
	for _, oldManagerItem := range oldManager {
		oldManagerRule = append(oldManagerRule, oldManagerItem)
	}
	var newManagerRule []interface{}
	for _, newManagerItem := range newManager {
		newManagerRule = append(newManagerRule, newManagerItem)
	}

	logs, sub, err := _RWAIdentityRegistry.contract.WatchLogs(opts, "KYCManagerUpdated", oldManagerRule, newManagerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RWAIdentityRegistryKYCManagerUpdated)
				if err := _RWAIdentityRegistry.contract.UnpackLog(event, "KYCManagerUpdated", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseKYCManagerUpdated is a log parse operation binding the contract event 0x9412ed1ce06b5194d9706839faa4eda1a46d8a47ce88d53d09076dc450c26c64.
//
// Solidity: event KYCManagerUpdated(address indexed oldManager, address indexed newManager)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) ParseKYCManagerUpdated(log types.Log) (*RWAIdentityRegistryKYCManagerUpdated, error) {
	event := new(RWAIdentityRegistryKYCManagerUpdated)
	if err := _RWAIdentityRegistry.contract.UnpackLog(event, "KYCManagerUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RWAIdentityRegistryOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the RWAIdentityRegistry contract.
type RWAIdentityRegistryOwnershipTransferredIterator struct {
	Event *RWAIdentityRegistryOwnershipTransferred // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RWAIdentityRegistryOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RWAIdentityRegistryOwnershipTransferred)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RWAIdentityRegistryOwnershipTransferred)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RWAIdentityRegistryOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RWAIdentityRegistryOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RWAIdentityRegistryOwnershipTransferred represents a OwnershipTransferred event raised by the RWAIdentityRegistry contract.
type RWAIdentityRegistryOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*RWAIdentityRegistryOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _RWAIdentityRegistry.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &RWAIdentityRegistryOwnershipTransferredIterator{contract: _RWAIdentityRegistry.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *RWAIdentityRegistryOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _RWAIdentityRegistry.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RWAIdentityRegistryOwnershipTransferred)
				if err := _RWAIdentityRegistry.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOwnershipTransferred is a log parse operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) ParseOwnershipTransferred(log types.Log) (*RWAIdentityRegistryOwnershipTransferred, error) {
	event := new(RWAIdentityRegistryOwnershipTransferred)
	if err := _RWAIdentityRegistry.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RWAIdentityRegistryTrustedIssuersRegistrySetIterator is returned from FilterTrustedIssuersRegistrySet and is used to iterate over the raw logs and unpacked data for TrustedIssuersRegistrySet events raised by the RWAIdentityRegistry contract.
type RWAIdentityRegistryTrustedIssuersRegistrySetIterator struct {
	Event *RWAIdentityRegistryTrustedIssuersRegistrySet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RWAIdentityRegistryTrustedIssuersRegistrySetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RWAIdentityRegistryTrustedIssuersRegistrySet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RWAIdentityRegistryTrustedIssuersRegistrySet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RWAIdentityRegistryTrustedIssuersRegistrySetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RWAIdentityRegistryTrustedIssuersRegistrySetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RWAIdentityRegistryTrustedIssuersRegistrySet represents a TrustedIssuersRegistrySet event raised by the RWAIdentityRegistry contract.
type RWAIdentityRegistryTrustedIssuersRegistrySet struct {
	TrustedIssuersRegistry common.Address
	Raw                    types.Log // Blockchain specific contextual infos
}

// FilterTrustedIssuersRegistrySet is a free log retrieval operation binding the contract event 0x1b98cb79e6f73020175fe87333f1b91ad6a881519c0afe30340c2599b2b4bde0.
//
// Solidity: event TrustedIssuersRegistrySet(address indexed trustedIssuersRegistry)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) FilterTrustedIssuersRegistrySet(opts *bind.FilterOpts, trustedIssuersRegistry []common.Address) (*RWAIdentityRegistryTrustedIssuersRegistrySetIterator, error) {

	var trustedIssuersRegistryRule []interface{}
	for _, trustedIssuersRegistryItem := range trustedIssuersRegistry {
		trustedIssuersRegistryRule = append(trustedIssuersRegistryRule, trustedIssuersRegistryItem)
	}

	logs, sub, err := _RWAIdentityRegistry.contract.FilterLogs(opts, "TrustedIssuersRegistrySet", trustedIssuersRegistryRule)
	if err != nil {
		return nil, err
	}
	return &RWAIdentityRegistryTrustedIssuersRegistrySetIterator{contract: _RWAIdentityRegistry.contract, event: "TrustedIssuersRegistrySet", logs: logs, sub: sub}, nil
}

// WatchTrustedIssuersRegistrySet is a free log subscription operation binding the contract event 0x1b98cb79e6f73020175fe87333f1b91ad6a881519c0afe30340c2599b2b4bde0.
//
// Solidity: event TrustedIssuersRegistrySet(address indexed trustedIssuersRegistry)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) WatchTrustedIssuersRegistrySet(opts *bind.WatchOpts, sink chan<- *RWAIdentityRegistryTrustedIssuersRegistrySet, trustedIssuersRegistry []common.Address) (event.Subscription, error) {

	var trustedIssuersRegistryRule []interface{}
	for _, trustedIssuersRegistryItem := range trustedIssuersRegistry {
		trustedIssuersRegistryRule = append(trustedIssuersRegistryRule, trustedIssuersRegistryItem)
	}

	logs, sub, err := _RWAIdentityRegistry.contract.WatchLogs(opts, "TrustedIssuersRegistrySet", trustedIssuersRegistryRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RWAIdentityRegistryTrustedIssuersRegistrySet)
				if err := _RWAIdentityRegistry.contract.UnpackLog(event, "TrustedIssuersRegistrySet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseTrustedIssuersRegistrySet is a log parse operation binding the contract event 0x1b98cb79e6f73020175fe87333f1b91ad6a881519c0afe30340c2599b2b4bde0.
//
// Solidity: event TrustedIssuersRegistrySet(address indexed trustedIssuersRegistry)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) ParseTrustedIssuersRegistrySet(log types.Log) (*RWAIdentityRegistryTrustedIssuersRegistrySet, error) {
	event := new(RWAIdentityRegistryTrustedIssuersRegistrySet)
	if err := _RWAIdentityRegistry.contract.UnpackLog(event, "TrustedIssuersRegistrySet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RWAIdentityRegistryUserRemovedIterator is returned from FilterUserRemoved and is used to iterate over the raw logs and unpacked data for UserRemoved events raised by the RWAIdentityRegistry contract.
type RWAIdentityRegistryUserRemovedIterator struct {
	Event *RWAIdentityRegistryUserRemoved // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RWAIdentityRegistryUserRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RWAIdentityRegistryUserRemoved)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RWAIdentityRegistryUserRemoved)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RWAIdentityRegistryUserRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RWAIdentityRegistryUserRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RWAIdentityRegistryUserRemoved represents a UserRemoved event raised by the RWAIdentityRegistry contract.
type RWAIdentityRegistryUserRemoved struct {
	User common.Address
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterUserRemoved is a free log retrieval operation binding the contract event 0xe9dce8c992623ce791725b21e857e33248d1f190a25b5168313420eebdaae99d.
//
// Solidity: event UserRemoved(address indexed user)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) FilterUserRemoved(opts *bind.FilterOpts, user []common.Address) (*RWAIdentityRegistryUserRemovedIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _RWAIdentityRegistry.contract.FilterLogs(opts, "UserRemoved", userRule)
	if err != nil {
		return nil, err
	}
	return &RWAIdentityRegistryUserRemovedIterator{contract: _RWAIdentityRegistry.contract, event: "UserRemoved", logs: logs, sub: sub}, nil
}

// WatchUserRemoved is a free log subscription operation binding the contract event 0xe9dce8c992623ce791725b21e857e33248d1f190a25b5168313420eebdaae99d.
//
// Solidity: event UserRemoved(address indexed user)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) WatchUserRemoved(opts *bind.WatchOpts, sink chan<- *RWAIdentityRegistryUserRemoved, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _RWAIdentityRegistry.contract.WatchLogs(opts, "UserRemoved", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RWAIdentityRegistryUserRemoved)
				if err := _RWAIdentityRegistry.contract.UnpackLog(event, "UserRemoved", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUserRemoved is a log parse operation binding the contract event 0xe9dce8c992623ce791725b21e857e33248d1f190a25b5168313420eebdaae99d.
//
// Solidity: event UserRemoved(address indexed user)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) ParseUserRemoved(log types.Log) (*RWAIdentityRegistryUserRemoved, error) {
	event := new(RWAIdentityRegistryUserRemoved)
	if err := _RWAIdentityRegistry.contract.UnpackLog(event, "UserRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RWAIdentityRegistryUserVerifiedIterator is returned from FilterUserVerified and is used to iterate over the raw logs and unpacked data for UserVerified events raised by the RWAIdentityRegistry contract.
type RWAIdentityRegistryUserVerifiedIterator struct {
	Event *RWAIdentityRegistryUserVerified // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RWAIdentityRegistryUserVerifiedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RWAIdentityRegistryUserVerified)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RWAIdentityRegistryUserVerified)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RWAIdentityRegistryUserVerifiedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RWAIdentityRegistryUserVerifiedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RWAIdentityRegistryUserVerified represents a UserVerified event raised by the RWAIdentityRegistry contract.
type RWAIdentityRegistryUserVerified struct {
	User         common.Address
	Country      uint16
	IdentityHash [32]byte
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterUserVerified is a free log retrieval operation binding the contract event 0xa3c7f65a88e1b403c88fde997f6c3fc9747865dc6b84a7e5ffe22624feef40f3.
//
// Solidity: event UserVerified(address indexed user, uint16 country, bytes32 identityHash)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) FilterUserVerified(opts *bind.FilterOpts, user []common.Address) (*RWAIdentityRegistryUserVerifiedIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _RWAIdentityRegistry.contract.FilterLogs(opts, "UserVerified", userRule)
	if err != nil {
		return nil, err
	}
	return &RWAIdentityRegistryUserVerifiedIterator{contract: _RWAIdentityRegistry.contract, event: "UserVerified", logs: logs, sub: sub}, nil
}

// WatchUserVerified is a free log subscription operation binding the contract event 0xa3c7f65a88e1b403c88fde997f6c3fc9747865dc6b84a7e5ffe22624feef40f3.
//
// Solidity: event UserVerified(address indexed user, uint16 country, bytes32 identityHash)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) WatchUserVerified(opts *bind.WatchOpts, sink chan<- *RWAIdentityRegistryUserVerified, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _RWAIdentityRegistry.contract.WatchLogs(opts, "UserVerified", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RWAIdentityRegistryUserVerified)
				if err := _RWAIdentityRegistry.contract.UnpackLog(event, "UserVerified", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUserVerified is a log parse operation binding the contract event 0xa3c7f65a88e1b403c88fde997f6c3fc9747865dc6b84a7e5ffe22624feef40f3.
//
// Solidity: event UserVerified(address indexed user, uint16 country, bytes32 identityHash)
func (_RWAIdentityRegistry *RWAIdentityRegistryFilterer) ParseUserVerified(log types.Log) (*RWAIdentityRegistryUserVerified, error) {
	event := new(RWAIdentityRegistryUserVerified)
	if err := _RWAIdentityRegistry.contract.UnpackLog(event, "UserVerified", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
