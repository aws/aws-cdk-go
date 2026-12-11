package awsbackup

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsbackup/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates a logical container to where backups may be copied.
//
// This request includes a name, the Region, the maximum number of retention days, the minimum number of retention days, and optionally can include tags and a creator request ID.
//
// > Do not include sensitive data, such as passport numbers, in the name of a backup vault.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var accessPolicy interface{}
//   var mergeStrategy IMergeStrategy
//
//   cfnLogicallyAirGappedBackupVaultPropsMixin := awscdkcfnpropertymixins.Aws_backup.NewCfnLogicallyAirGappedBackupVaultPropsMixin(&CfnLogicallyAirGappedBackupVaultMixinProps{
//   	AccessPolicy: accessPolicy,
//   	BackupVaultName: jsii.String("backupVaultName"),
//   	BackupVaultTags: map[string]*string{
//   		"backupVaultTagsKey": jsii.String("backupVaultTags"),
//   	},
//   	EncryptionKeyArn: jsii.String("encryptionKeyArn"),
//   	MaxRetentionDays: jsii.Number(123),
//   	MinRetentionDays: jsii.Number(123),
//   	MpaApprovalTeamArn: jsii.String("mpaApprovalTeamArn"),
//   	Notifications: &NotificationObjectTypeProperty{
//   		BackupVaultEvents: &[]*string{
//   			jsii.String("backupVaultEvents"),
//   		},
//   		SnsTopicArn: jsii.String("snsTopicArn"),
//   	},
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-backup-logicallyairgappedbackupvault.html
//
type CfnLogicallyAirGappedBackupVaultPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnLogicallyAirGappedBackupVaultMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnLogicallyAirGappedBackupVaultPropsMixin
type jsiiProxy_CfnLogicallyAirGappedBackupVaultPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnLogicallyAirGappedBackupVaultPropsMixin) Props() *CfnLogicallyAirGappedBackupVaultMixinProps {
	var returns *CfnLogicallyAirGappedBackupVaultMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLogicallyAirGappedBackupVaultPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::Backup::LogicallyAirGappedBackupVault`.
func NewCfnLogicallyAirGappedBackupVaultPropsMixin(props *CfnLogicallyAirGappedBackupVaultMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnLogicallyAirGappedBackupVaultPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnLogicallyAirGappedBackupVaultPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnLogicallyAirGappedBackupVaultPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_backup.CfnLogicallyAirGappedBackupVaultPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::Backup::LogicallyAirGappedBackupVault`.
func NewCfnLogicallyAirGappedBackupVaultPropsMixin_Override(c CfnLogicallyAirGappedBackupVaultPropsMixin, props *CfnLogicallyAirGappedBackupVaultMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_backup.CfnLogicallyAirGappedBackupVaultPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnLogicallyAirGappedBackupVaultPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnLogicallyAirGappedBackupVaultPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_backup.CfnLogicallyAirGappedBackupVaultPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnLogicallyAirGappedBackupVaultPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_backup.CfnLogicallyAirGappedBackupVaultPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnLogicallyAirGappedBackupVaultPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnLogicallyAirGappedBackupVaultPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

