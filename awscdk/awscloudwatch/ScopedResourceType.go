package awscloudwatch

import (
	_init_ "github.com/aws/aws-cdk-go/awscdk/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
)

// A resource type that a resource scope limits scoped actions to.
//
// Example:
//   var space Space
//   var sre IRole
//
//
//   // Lists and opens only the dashboards tagged Team=sre
//   cloudwatch.NewAccessGrant(this, jsii.String("SreDashboards"), &AccessGrantProps{
//   	Space: Space,
//   	Principal: cloudwatch.AccessGrantPrincipal_IamRole(sre),
//   	Permission: cloudwatch.AccessGrantPermission_Custom([]ScopedAction{
//   		&ScopedAction{
//   			Actions: &[]*string{
//   				jsii.String("cloudwatch:ListOmniDashboards"),
//   				jsii.String("cloudwatch:GetOmniDashboard"),
//   			},
//   			Resources: &[]ResourceScope{
//   				&ResourceScope{
//   					ResourceType: cloudwatch.ScopedResourceType_OMNI_DASHBOARD(),
//   					Tags: map[string]*string{
//   						"Team": jsii.String("sre"),
//   					},
//   				},
//   			},
//   		},
//   	}),
//   })
//
type ScopedResourceType interface {
	// The CloudFormation `ResourceType` value.
	Value() *string
}

// The jsii proxy struct for ScopedResourceType
type jsiiProxy_ScopedResourceType struct {
	_ byte // padding
}

func (j *jsiiProxy_ScopedResourceType) Value() *string {
	var returns *string
	_jsii_.Get(
		j,
		"value",
		&returns,
	)
	return returns
}


// A resource type without a static member, such as `Alert`.
func ScopedResourceType_Of(value *string) ScopedResourceType {
	_init_.Initialize()

	if err := validateScopedResourceType_OfParameters(value); err != nil {
		panic(err)
	}
	var returns ScopedResourceType

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_cloudwatch.ScopedResourceType",
		"of",
		[]interface{}{value},
		&returns,
	)

	return returns
}

func ScopedResourceType_ACCESS_PROFILE() ScopedResourceType {
	_init_.Initialize()
	var returns ScopedResourceType
	_jsii_.StaticGet(
		"aws-cdk-lib.aws_cloudwatch.ScopedResourceType",
		"ACCESS_PROFILE",
		&returns,
	)
	return returns
}

func ScopedResourceType_DATASET() ScopedResourceType {
	_init_.Initialize()
	var returns ScopedResourceType
	_jsii_.StaticGet(
		"aws-cdk-lib.aws_cloudwatch.ScopedResourceType",
		"DATASET",
		&returns,
	)
	return returns
}

func ScopedResourceType_OMNI_DASHBOARD() ScopedResourceType {
	_init_.Initialize()
	var returns ScopedResourceType
	_jsii_.StaticGet(
		"aws-cdk-lib.aws_cloudwatch.ScopedResourceType",
		"OMNI_DASHBOARD",
		&returns,
	)
	return returns
}

