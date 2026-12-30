package awssagemaker

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awssagemaker/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates a private space or a space used for real time collaboration in a domain.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnSpacePropsMixin := awscdkcfnpropertymixins.Aws_sagemaker.NewCfnSpacePropsMixin(&CfnSpaceMixinProps{
//   	DomainId: jsii.String("domainId"),
//   	OwnershipSettings: &OwnershipSettingsProperty{
//   		OwnerUserProfileName: jsii.String("ownerUserProfileName"),
//   	},
//   	SpaceDisplayName: jsii.String("spaceDisplayName"),
//   	SpaceName: jsii.String("spaceName"),
//   	SpaceSettings: &SpaceSettingsProperty{
//   		AppType: jsii.String("appType"),
//   		CodeEditorAppSettings: &SpaceCodeEditorAppSettingsProperty{
//   			AppLifecycleManagement: &SpaceAppLifecycleManagementProperty{
//   				IdleSettings: &SpaceIdleSettingsProperty{
//   					IdleTimeoutInMinutes: jsii.Number(123),
//   				},
//   			},
//   			DefaultResourceSpec: &ResourceSpecProperty{
//   				InstanceType: jsii.String("instanceType"),
//   				LifecycleConfigArn: jsii.String("lifecycleConfigArn"),
//   				SageMakerImageArn: jsii.String("sageMakerImageArn"),
//   				SageMakerImageVersionArn: jsii.String("sageMakerImageVersionArn"),
//   				TrainingPlanArn: jsii.String("trainingPlanArn"),
//   			},
//   		},
//   		CustomFileSystems: &[]interface{}{
//   			&CustomFileSystemProperty{
//   				EfsFileSystem: &EFSFileSystemProperty{
//   					FileSystemId: jsii.String("fileSystemId"),
//   				},
//   				FSxLustreFileSystem: &FSxLustreFileSystemProperty{
//   					FileSystemId: jsii.String("fileSystemId"),
//   				},
//   				S3FileSystem: &S3FileSystemProperty{
//   					S3Uri: jsii.String("s3Uri"),
//   				},
//   			},
//   		},
//   		JupyterLabAppSettings: &SpaceJupyterLabAppSettingsProperty{
//   			AppLifecycleManagement: &SpaceAppLifecycleManagementProperty{
//   				IdleSettings: &SpaceIdleSettingsProperty{
//   					IdleTimeoutInMinutes: jsii.Number(123),
//   				},
//   			},
//   			CodeRepositories: &[]interface{}{
//   				&CodeRepositoryProperty{
//   					RepositoryUrl: jsii.String("repositoryUrl"),
//   				},
//   			},
//   			DefaultResourceSpec: &ResourceSpecProperty{
//   				InstanceType: jsii.String("instanceType"),
//   				LifecycleConfigArn: jsii.String("lifecycleConfigArn"),
//   				SageMakerImageArn: jsii.String("sageMakerImageArn"),
//   				SageMakerImageVersionArn: jsii.String("sageMakerImageVersionArn"),
//   				TrainingPlanArn: jsii.String("trainingPlanArn"),
//   			},
//   		},
//   		JupyterServerAppSettings: &JupyterServerAppSettingsProperty{
//   			DefaultResourceSpec: &ResourceSpecProperty{
//   				InstanceType: jsii.String("instanceType"),
//   				LifecycleConfigArn: jsii.String("lifecycleConfigArn"),
//   				SageMakerImageArn: jsii.String("sageMakerImageArn"),
//   				SageMakerImageVersionArn: jsii.String("sageMakerImageVersionArn"),
//   				TrainingPlanArn: jsii.String("trainingPlanArn"),
//   			},
//   			LifecycleConfigArns: &[]*string{
//   				jsii.String("lifecycleConfigArns"),
//   			},
//   		},
//   		KernelGatewayAppSettings: &KernelGatewayAppSettingsProperty{
//   			CustomImages: &[]interface{}{
//   				&CustomImageProperty{
//   					AppImageConfigName: jsii.String("appImageConfigName"),
//   					ImageName: jsii.String("imageName"),
//   					ImageVersionNumber: jsii.Number(123),
//   				},
//   			},
//   			DefaultResourceSpec: &ResourceSpecProperty{
//   				InstanceType: jsii.String("instanceType"),
//   				LifecycleConfigArn: jsii.String("lifecycleConfigArn"),
//   				SageMakerImageArn: jsii.String("sageMakerImageArn"),
//   				SageMakerImageVersionArn: jsii.String("sageMakerImageVersionArn"),
//   				TrainingPlanArn: jsii.String("trainingPlanArn"),
//   			},
//   			LifecycleConfigArns: &[]*string{
//   				jsii.String("lifecycleConfigArns"),
//   			},
//   		},
//   		RemoteAccess: jsii.String("remoteAccess"),
//   		SpaceManagedResources: jsii.String("spaceManagedResources"),
//   		SpaceStorageSettings: &SpaceStorageSettingsProperty{
//   			EbsStorageSettings: &EbsStorageSettingsProperty{
//   				EbsVolumeSizeInGb: jsii.Number(123),
//   			},
//   		},
//   	},
//   	SpaceSharingSettings: &SpaceSharingSettingsProperty{
//   		SharingType: jsii.String("sharingType"),
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-space.html
//
type CfnSpacePropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnSpaceMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnSpacePropsMixin
type jsiiProxy_CfnSpacePropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnSpacePropsMixin) Props() *CfnSpaceMixinProps {
	var returns *CfnSpaceMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSpacePropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::SageMaker::Space`.
func NewCfnSpacePropsMixin(props *CfnSpaceMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnSpacePropsMixin {
	_init_.Initialize()

	if err := validateNewCfnSpacePropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnSpacePropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnSpacePropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::SageMaker::Space`.
func NewCfnSpacePropsMixin_Override(c CfnSpacePropsMixin, props *CfnSpaceMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnSpacePropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnSpacePropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnSpacePropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnSpacePropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnSpacePropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnSpacePropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnSpacePropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnSpacePropsMixin) Supports(construct constructs.IConstruct) *bool {
	if err := c.validateSupportsParameters(construct); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.Invoke(
		c,
		"supports",
		[]interface{}{construct},
		&returns,
	)

	return returns
}

