package awscloudwatch

import (
	_init_ "github.com/aws/aws-cdk-go/awscdk/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
)

// A signal type that row scopes apply to.
//
// Example:
//   var space Space
//   var checkoutTeam IRole
//
//
//   // Viewer access, with log and trace queries filtered to rows where
//   // (service.name = checkout AND environment = prod) OR (service.name = payments)
//   cloudwatch.NewAccessGrant(this, jsii.String("CheckoutView"), &AccessGrantProps{
//   	Space: Space,
//   	Principal: cloudwatch.AccessGrantPrincipal_IamRole(checkoutTeam),
//   	Permission: cloudwatch.AccessGrantPermission_READ().WithActionScopes([]ScopedAction{
//   		&ScopedAction{
//   			Actions: &[]*string{
//   				jsii.String("cloudwatch:GetRecords"),
//   				jsii.String("cloudwatch:GetMetricData"),
//   				jsii.String("cloudwatch:ListMetrics"),
//   			},
//   			Resources: &[]ResourceScope{
//   				&ResourceScope{
//   					ResourceType: cloudwatch.ScopedResourceType_DATASET(),
//   					DataScope: &DataScope{
//   						SignalTypes: &[]SignalType{
//   							cloudwatch.SignalType_LOGS(),
//   							cloudwatch.SignalType_TRACES(),
//   						},
//   						RowScopeGroups: &[]RowScopeGroup{
//   							&RowScopeGroup{
//   								Conditions: &[]RowScope{
//   									&RowScope{
//   										Field: jsii.String("resource['attributes']['service.name']"),
//   										Values: &[]*string{
//   											jsii.String("checkout"),
//   										},
//   									},
//   									&RowScope{
//   										Field: jsii.String("resource['attributes']['deployment.environment.name']"),
//   										Values: &[]*string{
//   											jsii.String("prod"),
//   										},
//   									},
//   								},
//   							},
//   							&RowScopeGroup{
//   								Conditions: &[]RowScope{
//   									&RowScope{
//   										Field: jsii.String("resource['attributes']['service.name']"),
//   										Values: &[]*string{
//   											jsii.String("payments"),
//   										},
//   									},
//   								},
//   							},
//   						},
//   					},
//   				},
//   			},
//   		},
//   	}),
//   })
//
type SignalType interface {
	// The CloudFormation `SignalTypes` value.
	Value() *string
}

// The jsii proxy struct for SignalType
type jsiiProxy_SignalType struct {
	_ byte // padding
}

func (j *jsiiProxy_SignalType) Value() *string {
	var returns *string
	_jsii_.Get(
		j,
		"value",
		&returns,
	)
	return returns
}


// A signal type without a static member.
func SignalType_Of(value *string) SignalType {
	_init_.Initialize()

	if err := validateSignalType_OfParameters(value); err != nil {
		panic(err)
	}
	var returns SignalType

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_cloudwatch.SignalType",
		"of",
		[]interface{}{value},
		&returns,
	)

	return returns
}

func SignalType_LOGS() SignalType {
	_init_.Initialize()
	var returns SignalType
	_jsii_.StaticGet(
		"aws-cdk-lib.aws_cloudwatch.SignalType",
		"LOGS",
		&returns,
	)
	return returns
}

func SignalType_TRACES() SignalType {
	_init_.Initialize()
	var returns SignalType
	_jsii_.StaticGet(
		"aws-cdk-lib.aws_cloudwatch.SignalType",
		"TRACES",
		&returns,
	)
	return returns
}

