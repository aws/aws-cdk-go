package awscloudwatch

import (
	_init_ "github.com/aws/aws-cdk-go/awscdk/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/constructs-go/constructs/v10"
)

// The body of an `OmniDashboard`: a JSON document that CloudWatch Omni interprets.
//
// The body format is defined by the service. The construct passes the JSON through as given, so
// any panel the service accepts can be used.
//
// Example:
//   var space Space
//
//
//   cloudwatch.NewOmniDashboard(this, jsii.String("FromFile"), &OmniDashboardProps{
//   	Space: Space,
//   	OmniDashboardName: jsii.String("from-file"),
//   	Body: cloudwatch.OmniDashboardBody_FromFile(path.join(__dirname, jsii.String("dashboard.json"))),
//   })
//
type OmniDashboardBody interface {
	// Produce the JSON string for a dashboard in the given scope.
	Bind(scope constructs.Construct) *OmniDashboardBodyConfig
}

// The jsii proxy struct for OmniDashboardBody
type jsiiProxy_OmniDashboardBody struct {
	_ byte // padding
}

func NewOmniDashboardBody_Override(o OmniDashboardBody) {
	_init_.Initialize()

	_jsii_.Create(
		"aws-cdk-lib.aws_cloudwatch.OmniDashboardBody",
		nil, // no parameters
		o,
	)
}

// A body read from a JSON file when the dashboard is defined.
func OmniDashboardBody_FromFile(filePath *string) OmniDashboardBody {
	_init_.Initialize()

	if err := validateOmniDashboardBody_FromFileParameters(filePath); err != nil {
		panic(err)
	}
	var returns OmniDashboardBody

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_cloudwatch.OmniDashboardBody",
		"fromFile",
		[]interface{}{filePath},
		&returns,
	)

	return returns
}

// A body given as an object, serialized to JSON.
//
// Values in the object may be tokens, such as resource attributes.
func OmniDashboardBody_FromObject(body *map[string]interface{}) OmniDashboardBody {
	_init_.Initialize()

	if err := validateOmniDashboardBody_FromObjectParameters(body); err != nil {
		panic(err)
	}
	var returns OmniDashboardBody

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_cloudwatch.OmniDashboardBody",
		"fromObject",
		[]interface{}{body},
		&returns,
	)

	return returns
}

// A body given as a JSON string.
func OmniDashboardBody_FromString(json *string) OmniDashboardBody {
	_init_.Initialize()

	if err := validateOmniDashboardBody_FromStringParameters(json); err != nil {
		panic(err)
	}
	var returns OmniDashboardBody

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_cloudwatch.OmniDashboardBody",
		"fromString",
		[]interface{}{json},
		&returns,
	)

	return returns
}

func (o *jsiiProxy_OmniDashboardBody) Bind(scope constructs.Construct) *OmniDashboardBodyConfig {
	if err := o.validateBindParameters(scope); err != nil {
		panic(err)
	}
	var returns *OmniDashboardBodyConfig

	_jsii_.Invoke(
		o,
		"bind",
		[]interface{}{scope},
		&returns,
	)

	return returns
}

